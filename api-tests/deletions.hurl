# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "deletions"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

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

# sam writes a password to karo and karo's AI
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo @karo/api hunter2"}
HTTP 200
[Captures]
message: jsonpath "$.id"

# karo approves it
POST {{url}}/api/rooms/{{room}}/messages/{{message}}/approvals
Authorization: Bearer {{karo_token}}
{"agent": "api"}
HTTP 200
[Captures]
approval: jsonpath "$.id"

# nobody deletes without a login
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
HTTP 401

# an AI can't delete
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
Authorization: Bearer {{aiToken}}
HTTP 401

# karo can't delete what sam wrote
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
Authorization: Bearer {{karo_token}}
HTTP 403
[Asserts]
jsonpath "$.detail" == "you can only delete your own messages and those of your AIs"

# an approval can't be deleted
DELETE {{url}}/api/rooms/{{room}}/messages/{{approval}}
Authorization: Bearer {{karo_token}}
HTTP 403
[Asserts]
jsonpath "$.detail" == "only what someone wrote can be deleted"

# something that is no ID is refused
DELETE {{url}}/api/rooms/{{room}}/messages/1
Authorization: Bearer {{sam_token}}
HTTP 422

# deleting a message that isn't there
DELETE {{url}}/api/rooms/{{room}}/messages/01a3f2c0-0000-7000-8000-000000000999
Authorization: Bearer {{sam_token}}
HTTP 404

# sam deletes it
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
Authorization: Bearer {{sam_token}}
HTTP 204

# deleting it again changes nothing
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
Authorization: Bearer {{sam_token}}
HTTP 204

# a page that has the approval hears of it, once
GET {{url}}/api/rooms/{{room}}/messages?after={{approval}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].author" == "sam"
jsonpath "$[0].deletes" == "{{message}}"
jsonpath "$[0].text" == ""

# the history shows who wrote it, without the text
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
body not contains "hunter2"
jsonpath "$.messages[?(@.id == '{{message}}')].author" == "sam"
jsonpath "$.messages[?(@.id == '{{message}}')].deleted" == true
jsonpath "$.messages[?(@.id == '{{message}}')].text" == ""
jsonpath "$.messages[?(@.id == '{{message}}')].mentions" not exists
jsonpath "$.messages[?(@.id == '{{message}}')].waitsFor" not exists

# it can't be approved anymore
POST {{url}}/api/rooms/{{room}}/messages/{{message}}/approvals
Authorization: Bearer {{karo_token}}
{"agent": "api"}
HTTP 404

# karo asks his AI something
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "@karo/api are you there?"}
HTTP 200

# the AI gets that, and neither the text nor the approval
GET {{url}}/api/agent/messages
Authorization: Bearer {{aiToken}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].text" == "@karo/api are you there?"
