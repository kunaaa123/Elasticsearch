package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type BranchInterest struct {
	ID   int               `json:"id"`
	Name map[string]string `json:"name"`
	Raw  json.RawMessage   `json:"-"`
}

type BranchAggregate struct {
	BranchID   int               `json:"branch_id"`
	BranchName map[string]string `json:"branch_name"`
	ProvinceID *int              `json:"province_id"`
	Interests  []BranchInterest  `json:"interests"`
	UpdatedAt  string            `json:"updated_at"`
}

type ProductOption struct {
	NormalPrice  *float64 `json:"normal_price_thb"`
	TagthaiPrice *float64 `json:"tagthai_price_thb"`
}

type ProductBranch struct {
	BranchID   int               `json:"branch_id"`
	BranchName map[string]string `json:"branch_name"`
	ProvinceID *int              `json:"province_id"`
	Interests  []BranchInterest  `json:"interests"`
	UpdatedAt  string            `json:"updated_at"`
}

type ProductAggregate struct {
	ProductID   int               `json:"product_id"`
	ProductName map[string]string `json:"product_name"`
	UpdatedAt   string            `json:"updated_at"`
	Options     []ProductOption   `json:"options"`
	Branches    []ProductBranch   `json:"branches"`
}

type AggregateRepository interface {
	LoadBranchAggregate(db *gorm.DB, branchID int) (*BranchAggregate, error)
	LoadProductAggregate(db *gorm.DB, productID int) (*ProductAggregate, error)
}

type aggregateRepo struct{}

func NewAggregateRepository() AggregateRepository { return &aggregateRepo{} }

func parseNameJSON(raw string) map[string]string {
	m := map[string]string{}
	_ = json.Unmarshal([]byte(raw), &m)
	return m
}

func parseInterestsRaw(raw sql.NullString) []BranchInterest {
	if !raw.Valid || raw.String == "" {
		return []BranchInterest{}
	}
	parts := strings.Split(raw.String, "|||")
	out := make([]BranchInterest, 0, len(parts))
	for _, part := range parts {
		pair := strings.SplitN(part, "::", 2)
		if len(pair) != 2 {
			continue
		}
		var nm map[string]string
		_ = json.Unmarshal([]byte(pair[1]), &nm)
		out = append(out, BranchInterest{
			ID:   atoi(pair[0]),
			Name: nm,
		})
	}
	return out
}

func atoi(s string) int {
	var v int
	_, _ = fmt.Sscanf(s, "%d", &v)
	return v
}

func (r *aggregateRepo) LoadBranchAggregate(db *gorm.DB, branchID int) (*BranchAggregate, error) {
	var rows []struct {
		BranchID        int
		BranchNameJSON  string
		BranchUpdatedAt string
		ProvinceID      *int
		InterestsRaw    sql.NullString
	}
	q := `
SELECT
    branch.id AS branch_id,
    branch.name AS branch_name_json,
    branch.updated_at AS branch_updated_at,
    branch_location.province_id,
    GROUP_CONCAT(CONCAT(interest.id, '::', interest.name) SEPARATOR '|||') AS interests_raw
FROM branch
LEFT JOIN branch_location ON branch_location.branch_id = branch.id
LEFT JOIN branches_interests ON branches_interests.branch_id = branch.id
LEFT JOIN interest ON interest.id = branches_interests.interest_id
WHERE branch.id = ?
GROUP BY branch.id, branch_location.province_id;
`
	if err := db.Raw(q, branchID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	// ใช้ row แรก (กรณีหลาย province จะได้หลาย doc ถ้าอยากแตก doc ต่อตัว province ให้ loop)
	row := rows[0]
	agg := &BranchAggregate{
		BranchID:   row.BranchID,
		BranchName: parseNameJSON(row.BranchNameJSON),
		ProvinceID: row.ProvinceID,
		Interests:  parseInterestsRaw(row.InterestsRaw),
		UpdatedAt:  row.BranchUpdatedAt,
	}
	return agg, nil
}

func (r *aggregateRepo) LoadProductAggregate(db *gorm.DB, productID int) (*ProductAggregate, error) {
	var rows []struct {
		ProductID        int
		ProductNameJSON  string
		ProductUpdatedAt string
		NormalPriceTHB   *float64
		TagthaiPriceTHB  *float64
		BranchID         *int
		BranchNameJSON   *string
		BranchUpdatedAt  *string
		ProvinceID       *int
		InterestsRaw     sql.NullString
		OptionID         *int
	}
	q := `
SELECT
    product.id AS product_id,
    product.name AS product_name_json,
    product.updated_at AS product_updated_at,
    product_option.id AS option_id,
    product_option.normal_price_thb,
    product_option.tagthai_price_thb,
    branch.id AS branch_id,
    branch.name AS branch_name_json,
    branch.updated_at AS branch_updated_at,
    branch_location.province_id AS province_id,
    GROUP_CONCAT(CONCAT(interest.id, '::', interest.name) SEPARATOR '|||') AS interests_raw
FROM product
LEFT JOIN product_option ON product_option.product_id = product.id
LEFT JOIN branches_products ON branches_products.product_id = product.id
LEFT JOIN branch ON branch.id = branches_products.branch_id
LEFT JOIN branch_location ON branch_location.branch_id = branch.id
LEFT JOIN branches_interests ON branches_interests.branch_id = branch.id
LEFT JOIN interest ON interest.id = branches_interests.interest_id
WHERE product.id = ?
GROUP BY
    product.id,
    product_option.id,
    branch.id,
    branch_location.province_id;
`
	if err := db.Raw(q, productID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	agg := &ProductAggregate{
		ProductID:   rows[0].ProductID,
		ProductName: parseNameJSON(rows[0].ProductNameJSON),
		UpdatedAt:   rows[0].ProductUpdatedAt,
		Options:     []ProductOption{},
		Branches:    []ProductBranch{},
	}
	optionsSeen := map[string]bool{}
	branchesSeen := map[int]bool{}
	for _, rrow := range rows {
		if rrow.NormalPriceTHB != nil || rrow.TagthaiPriceTHB != nil {
			key := fmt.Sprintf("%v|%v", rrow.NormalPriceTHB, rrow.TagthaiPriceTHB)
			if !optionsSeen[key] {
				agg.Options = append(agg.Options, ProductOption{
					NormalPrice:  rrow.NormalPriceTHB,
					TagthaiPrice: rrow.TagthaiPriceTHB,
				})
				optionsSeen[key] = true
			}
		}
		if rrow.BranchID != nil && !branchesSeen[*rrow.BranchID] {
			bName := map[string]string{}
			if rrow.BranchNameJSON != nil {
				bName = parseNameJSON(*rrow.BranchNameJSON)
			}
			agg.Branches = append(agg.Branches, ProductBranch{
				BranchID:   *rrow.BranchID,
				BranchName: bName,
				ProvinceID: rrow.ProvinceID,
				Interests:  parseInterestsRaw(rrow.InterestsRaw),
				UpdatedAt:  valueOrEmpty(rrow.BranchUpdatedAt),
			})
			branchesSeen[*rrow.BranchID] = true
		}
	}
	return agg, nil
}

func valueOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
