package elastic

import "encoding/json"

func BuildBranchDoc(
	id int,
	name map[string]string,
	provinceID *int,
	interests []map[string]interface{},
	updatedAt string,
) ([]byte, error) {
	doc := map[string]interface{}{
		"id":          id,
		"name":        name,
		"province_id": provinceID,
		"interests":   interests,
		"updated_at":  updatedAt,
	}
	return json.Marshal(doc)
}
