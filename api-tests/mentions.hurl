# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "mentions"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# sam mentions karo
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo this is old"}
HTTP 200

# the first request only tells where to start
GET {{url}}/api/mentions
Authorization: Bearer {{karo_token}}
HTTP 200
[Captures]
start: jsonpath "$.lastMessageId"
[Asserts]
jsonpath "$.mentions" count == 0

# sam mentions karo again
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo this is new"}
HTTP 200
[Captures]
message: jsonpath "$.id"

# sam mentions karo's AI, which isn't karo
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo/api and you?"}
HTTP 200

# karo gets the new mention without its text
GET {{url}}/api/mentions?after={{start}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.mentions" count == 1
jsonpath "$.mentions[0].messageId" == "{{message}}"
jsonpath "$.mentions[0].roomName" == "mentions"
jsonpath "$.mentions[0].author" == "sam"
jsonpath "$.mentions[0].text" not exists

# sam gets nothing
GET {{url}}/api/mentions?after={{start}}
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$.mentions" count == 0

# a message that isn't there
GET {{url}}/api/mentions?after=01a3f2c0-0000-7000-8000-000000000999
Authorization: Bearer {{karo_token}}
HTTP 404
