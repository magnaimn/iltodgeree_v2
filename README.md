# document-api

```
curl -XPUT "http://localhost:9200/_snapshot/20250225" -H 'Content-Type: application/json' -d '{
  "type": "fs",
  "settings": {
    "location": "/data/backup",
    "compress": true
  }
}'
```

https://gitlab.com/iltodgeree/elasticsearch-api/-/blob/master/app/Services/APIServices.php?ref_type=heads


elasticdump \
  --input=my_mappings.json \
  --output=http://localhost:9200/iltodgeree \
  --type=mapping

  elasticdump \
  --input=my_data.json \
  --output=http://localhost:9200/iltodgeree \
  --type=data

elasticdump --input=iltodgeree.json --output=http://elastic:123@localhost:9200/iltodgeree --type=data

curl http://localhost:9200/iltodgeree/_mapping?pretty





```
PUT iltodgeree_v2
{
  "mappings": {
    "metadata": {
      "properties": {
        "signature_year": {
          "type": "keyword"
        }
      }
    }
  }
}
```


```
POST _reindex
{
  "source": {
    "index": "iltodgeree"
  },
  "dest": {
    "index": "iltodgeree_v2"
  }
}
```










```JSON
{
    "took": 108,
    "timed_out": false,
    "_shards": {
        "total": 5,
        "successful": 5,
        "skipped": 0,
        "failed": 0
    },
    "hits": {
        "total": 1214,
        "max_score": 0.0,
        "hits": []
    },
    "aggregations": {
        "contract_type_summary": {
            "doc_count_error_upper_bound": 0,
            "sum_other_doc_count": 0,
            "buckets": [
                {
                    "key": "Бичил уурхайгаар ашигт малтмал олборлох тухай гэрээ",
                    "value": "Artisanal mining agreement",
                    "doc_count": 112
                },
                {
                    "key": "Орон нутагтай хамтран ажиллах гэрээ",
                    "value": "Localcooperation agreement",
                    "doc_count": 27
                },
                {
                    "key": "Тусгай зөвшөөрлийн талбайд холбогдох арга хэмжээ авах, нөхөн сэргээх үйл ажиллагааны гэрээ",
                    "value": "Other",
                    "doc_count": 20
                },
                {
                    "key": "Газрын тосны эрлийн гэрээ",
                    "value": "Other",
                    "doc_count": 7
                },
                {
                    "key": "Ашиглалтын өмнөх гэрээ",
                    "value": "Pre-mining agreement",
                    "doc_count": 5
                },
                {
                    "key": "Олборлолт явуулж эхэлсэн тусгай зөвшөөрөл бүхий талбайд холбогдох арга хэмжээ авах, нөхөн сэргээх үйл ажиллагааны гэрээ",
                    "value": "Other",
                    "doc_count": 5
                },
                {
                    "key": "Ус ашиглах тухай гэрээ",
                    "value": "Contract on water use",
                    "doc_count": 5
                },
                {
                    "key": "Гол мөрний урсац бүрэлдэх эх, усны сан бүхий газрын хамгаалалтын бүс, ойн сан бүхий газарт ашигт малтмал хайх, ашиглахыг хориглох тухай хуулийн дагуу хийгдэх гэрээ",
                    "value": "Contract under the Law on Prohibiting minerals exploration and exploitation in water heads and protected zone of rivers and forested  areas",
                    "doc_count": 4
                },
                {
                    "key": "Бүтээн байгуулалтын гэрээ",
                    "value": "Development agreement",
                    "doc_count": 3
                },
                {
                    "key": "Газар ашиглах тухай гэрээ",
                    "value": "Land Lease Agreement",
                    "doc_count": 3
                },
                {
                    "key": "Улсын төсвийн хөрөнгөөр хийсэн хайгуулын ажлын зардлын нөхөн төлбөрийн гэрээ",
                    "value": "Other",
                    "doc_count": 3
                },
                {
                    "key": "Усны сан бүхий газрын энгийн хамгаалалттай бүсэд олборлолт явуулж эхэлсэн, тусгай зөвшөөрөл  бүхий талбайд холбогдох арга хэмжээ авах, нөхөн сэргээх үйл ажиллагааны гэрээ",
                    "value": "Other",
                    "doc_count": 3
                },
                {
                    "key": "Тест",
                    "value": "Other",
                    "doc_count": 2
                },
                {
                    "key": "Ус бохирдуулсны төлбөрийн гэрээ",
                    "value": "Other",
                    "doc_count": 2
                },
                {
                    "key": "Хамтын ажиллагааны төлөвлөгөө",
                    "value": "Memorandum of Understanding",
                    "doc_count": 2
                },
                {
                    "key": "БАЙГАЛЬ ОРЧНЫГ ХАМГААЛАХ, УУРХАЙ АШИГЛАХ, ҮЙЛДВЭР БАЙГУУЛАХТАЙ ХОЛБОГДСОН ДЭД БҮТЦИЙГ ХӨГЖҮҮЛЭХ, АЖЛЫН БАЙР НЭМЭГДҮҮЛЭХЭД ХАМТРАН АЖИЛЛАХ ГЭРЭЭ",
                    "value": "Other",
                    "doc_count": 1
                },
                {
                    "key": "НИЙГМИЙН ХАРИУЦЛАГЫН ГЭРЭЭ",
                    "value": "Other",
                    "doc_count": 1
                },
                {
                    "key": "Орд ашиглах гэрээ",
                    "value": "Agreement on exploitation of the deposit",
                    "doc_count": 1
                },
                {
                    "key": "Орхон аймаг ,”ЭРДМИН” ХХК-ийн 2022 оны хамтын ажиллагааны төлөвлөгөө",
                    "value": "Other",
                    "doc_count": 1
                },
                {
                    "key": "ТӨК-ийн худалдан авах гэрээ",
                    "value": "Procurement contracts of state owned enterprises",
                    "doc_count": 1
                },
                {
                    "key": "Төлөвлөгөө",
                    "value": "Other",
                    "doc_count": 1
                },
                {
                    "key": "Усны сан бүхий газрын энгийн хамгаалалттай бүсэд олборлолт явуулж эхэлсэн тусгай зөвшөөрөл бүхий талбайд холбогдох арга хэмжээ авах, нөхөн сэргээх үйл ажиллагааны гэрээ",
                    "value": "Other",
                    "doc_count": 1
                }
            ]
        }
    }
}
```


```JSON
[
{
                  "key": "Contract",
                  "doc_count": 939
              },
              {
                  "key": "Гэрээ",
                  "doc_count": 169
              },
              {
                  "key": "Social Agreement",
                  "doc_count": 56
              },
              {
                  "key": "Model Contract",
                  "doc_count": 38
              },
              {
                  "key": "Загвар гэрээ",
                  "doc_count": 4
              },
              {
                  "key": "Нийгмийн гэрээ",
                  "doc_count": 4
              },
              {
                  "key": "Environmental Impact Assessment",
                  "doc_count": 1
              },
              {
                  "key": "Project Plan",
                  "doc_count": 1
              },
              {
                  "key": "Ажил гүйцэтгэх гэрээ",
                  "doc_count": 1
              },
              {
                  "key": "Ус ашиглах гэрээ",
                  "doc_count": 1
              }
]
```











```JSON
{
    "took": 166,
    "timed_out": false,
    "_shards": {
        "total": 5,
        "successful": 5,
        "skipped": 0,
        "failed": 0
    },
    "hits": {
        "total": 1215,
        "max_score": 0.0,
        "hits": []
    },
    "aggregations": {
        "resources_summary": {
            "doc_count_error_upper_bound": 0,
            "sum_other_doc_count": 0,
            "buckets": [
                {
                    "key": "алт",
                    "value": "41",
                    "doc_count": 29
                },
                {
                    "key": "жонш",
                    "value": "91",
                    "doc_count": 14
                },
                {
                    "key": "нүүрсний давхаргын метан хий",
                    "value": "108",
                    "doc_count": 4
                },
                {
                    "key": "АЛТ",
                    "value": "41",
                    "doc_count": 3
                },
                {
                    "key": "Нүүрсний давхаргын метан хий",
                    "value": "108",
                    "doc_count": 3
                },
                {
                    "key": "Нүүрс",
                    "value": "27",
                    "doc_count": 2
                },
                {
                    "key": "зэс",
                    "value": "30",
                    "doc_count": 2
                },
                {
                    "key": "Copper",
                    "value": "30",
                    "doc_count": 1
                },
                {
                    "key": "Алт",
                    "value": "41",
                    "doc_count": 1
                },
                {
                    "key": "УС",
                    "value": "108",
                    "doc_count": 1
                },
                {
                    "key": "Хүрэн нүүрс",
                    "value": "23",
                    "doc_count": 1
                },
                {
                    "key": "газрын тос",
                    "value": "108",
                    "doc_count": 1
                },
                {
                    "key": "ус",
                    "value": "108",
                    "doc_count": 1
                },
                {
                    "key": "элс",
                    "value": "108",
                    "doc_count": 1
                }
            ]
        }
    }
}
```