package elastic

import "encoding/json"

func BuildProductDoc(
	id int,
	name map[string]string,
	options []map[string]interface{},
	branches []map[string]interface{},
	updatedAt string,
) ([]byte, error) {
	doc := map[string]interface{}{
		"id":         id,
		"name":       name,
		"options":    options,
		"branches":   branches,
		"updated_at": updatedAt,
	}
	return json.Marshal(doc)
}

func BuildOfferDoc(
	productID int,
	branchID int,
	productName []map[string]string,
	branchName []map[string]string,
	province []map[string]string,
	district []map[string]string,
	latitude float64,
	longitude float64,
	price float64,
	createdAt string,
	updatedAt string,
) ([]byte, error) {
	doc := map[string]interface{}{
		"product_id":   productID,
		"branch_id":    branchID,
		"product_name": productName,
		"branch_name":  branchName,
		"province":     province,
		"district":     district,
		"latitude":     latitude,
		"longitude":    longitude,
		"price":        price,
		"created_at":   createdAt,
		"updated_at":   updatedAt,
	}
	return json.Marshal(doc)
}
