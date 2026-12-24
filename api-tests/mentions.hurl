# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "mentions"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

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

# karo gets the new mention without its text. The other files run at the same
# time and mention karo in their rooms. With two mentions here, each of these
# would be a list.
GET {{url}}/api/mentions?after={{start}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.mentions[?(@.roomId=='{{room}}')].messageId" == "{{message}}"
jsonpath "$.mentions[?(@.roomId=='{{room}}')].roomName" == "mentions"
jsonpath "$.mentions[?(@.roomId=='{{room}}')].author" == "sam"
jsonpath "$.mentions[?(@.roomId=='{{room}}')].text" not exists

# sam gets nothing
GET {{url}}/api/mentions?after={{start}}
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$.mentions[?(@.roomId=='{{room}}')]" not exists

# karo mentions someone who isn't in the room yet
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "@lea will come"}
HTTP 200

# karo invites her
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "lea"}
HTTP 200

# she gets nothing from before she came
GET {{url}}/api/mentions?after={{start}}
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.mentions[?(@.roomId=='{{room}}')]" not exists

# after a message that isn't there, it only tells where to go on
GET {{url}}/api/mentions?after=01a3f2c0-0000-7000-8000-000000000999
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.mentions" count == 0
