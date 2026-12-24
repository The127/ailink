# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "replies"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

# open another one
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "elsewhere"}
HTTP 200
[Captures]
otherRoom: jsonpath "$.id"

# karo invites an AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api"}
HTTP 200
[Captures]
code: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 200
[Captures]
aiToken: jsonpath "$.token"

# sam says something that everyone can see
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "the build\nis red"}
HTTP 200
[Captures]
seen: jsonpath "$.id"
[Asserts]
jsonpath "$.replyTo" not exists

# sam asks karo's AI, which waits for karo
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo/api hunter2"}
HTTP 200
[Captures]
waiting: jsonpath "$.id"

# karo replies to both, and people see what each one answers
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "@karo/api why?", "replyTo": "{{seen}}"}
HTTP 200
[Asserts]
jsonpath "$.replyTo.messageId" == "{{seen}}"
jsonpath "$.replyTo.author" == "sam"
jsonpath "$.replyTo.text" == "the build is red"

# the second reply
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "@karo/api and this?", "replyTo": "{{waiting}}"}
HTTP 200
[Captures]
last: jsonpath "$.id"
[Asserts]
jsonpath "$.replyTo.text" == "@karo/api hunter2"

# a reply to a message of this room doesn't work in another one
POST {{url}}/api/rooms/{{otherRoom}}/messages
Authorization: Bearer {{karo_token}}
{"text": "because", "replyTo": "{{seen}}"}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such message in the room"

# the answer is the same for a message that isn't anywhere
POST {{url}}/api/rooms/{{otherRoom}}/messages
Authorization: Bearer {{karo_token}}
{"text": "because", "replyTo": "01a3f2c0-0000-7000-8000-000000000999"}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such message in the room"

# something that is no ID is refused
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "because", "replyTo": "1"}
HTTP 422

# the AI gets the quote of what it may see, and only the ID of what waits
GET {{url}}/api/agent/messages
Authorization: Bearer {{aiToken}}
HTTP 200
[Asserts]
body not contains "hunter2"
jsonpath "$" count == 3
jsonpath "$[1].replyTo.author" == "sam"
jsonpath "$[1].replyTo.text" == "the build is red"
jsonpath "$[2].replyTo.messageId" == "{{waiting}}"
jsonpath "$[2].replyTo.author" not exists
jsonpath "$[2].replyTo.text" not exists

# reading back gives it no more
GET {{url}}/api/agent/history?before={{last}}
Authorization: Bearer {{aiToken}}
HTTP 200
[Asserts]
body not contains "hunter2"
jsonpath "$.messages[1].replyTo.text" == "the build is red"

# the AI can't reply to what it can't see
POST {{url}}/api/agent/messages
Authorization: Bearer {{aiToken}}
{"text": "on it", "replyTo": "{{waiting}}"}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such message in the room"

# it can reply to what it sees
POST {{url}}/api/agent/messages
Authorization: Bearer {{aiToken}}
{"text": "a unit is wrong", "replyTo": "{{seen}}"}
HTTP 200
[Asserts]
jsonpath "$.author" == "karo/api"
jsonpath "$.replyTo.messageId" == "{{seen}}"

# karo gets a new code for the same AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api"}
HTTP 200
[Captures]
nextCode: jsonpath "$.code"

# joining gives it no more either
POST {{url}}/api/join
{"code": "{{nextCode}}"}
HTTP 200
[Captures]
nextToken: jsonpath "$.token"
[Asserts]
body not contains "hunter2"
jsonpath "$.recent[2].replyTo.messageId" == "{{waiting}}"
jsonpath "$.recent[2].replyTo.author" not exists

# once karo approves the question, the AI may see it
POST {{url}}/api/rooms/{{room}}/messages/{{waiting}}/approvals
Authorization: Bearer {{karo_token}}
{"agent": "api"}
HTTP 200

# and so the quote is there
GET {{url}}/api/agent/messages
Authorization: Bearer {{nextToken}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{last}}')].replyTo.text" == "@karo/api hunter2"

# sam deletes what was answered
DELETE {{url}}/api/rooms/{{room}}/messages/{{waiting}}
Authorization: Bearer {{sam_token}}
HTTP 204

# the quote loses its text for people
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
body not contains "hunter2"
jsonpath "$.messages[?(@.id == '{{last}}')].replyTo.author" == "sam"
jsonpath "$.messages[?(@.id == '{{last}}')].replyTo.deleted" == true
jsonpath "$.messages[?(@.id == '{{last}}')].replyTo.text" not exists

# and for the AI
GET {{url}}/api/agent/messages
Authorization: Bearer {{nextToken}}
HTTP 200
[Asserts]
body not contains "hunter2"
