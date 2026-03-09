GET _cat/indices?v

. ดู mapping ของแต่ละ index
GET branches/_mapping
GET products/_mapping
GET interests/_mapping

ดูจำนวนเอกสารในแต่ละ index
GET branches/_count
GET products/_count
GET interests/_count

 ดูข้อมูลตัวอย่างในแต่ละ index

GET branches/_search
{
  "size": 3
}

GET products/_search
{
  "size": 3
}

GET interests/_search
{
  "size": 3


}

 ค้นหาด้วยชื่อภาษาไทย/อังกฤษ

GET branches/_search
{
  "query": {
    "match": {
      "name.th": "กรุงเทพมหานคร"
    }
  }
}

GET products/_search
{
  "query": {
    "multi_match": {
      "query": "กาแฟ",
      "fields": ["name.en", "name.th"]
    }
  }
}
ค้นหาด้วยคำบางส่วน (partial)
GET products/_search
{
  "query": {
    "multi_match": {
      "query": "ข้าว",
      "fields": ["name.en", "name.th"]
    }
  }
}

GET branches/_doc/2
GET products/_doc/2
GET interests/_doc/2


GET products/_search
{
  "query": {
    "match_all": {}
  },
  "size": 10
}