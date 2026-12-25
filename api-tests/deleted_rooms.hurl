# karo opens a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "nobody should keep this"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# sam is in it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

# sam writes in it
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "the password is hunter2"}
HTTP 200

# sam gets a code for his AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{sam_token}}
{"name": "web"}
HTTP 200
[Captures]
code: jsonpath "$.code"

# the AI joins
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 200
[Captures]
web_token: jsonpath "$.token"

# sam gets another code, which nobody uses
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{sam_token}}
{"name": "cli"}
HTTP 200
[Captures]
unused_code: jsonpath "$.code"

# deleting the room needs a login
DELETE {{url}}/api/rooms/{{room}}
HTTP 401

# an AI can't delete the room
DELETE {{url}}/api/rooms/{{room}}
Authorization: Bearer {{web_token}}
HTTP 401

# someone who doesn't manage the room can't either
DELETE {{url}}/api/rooms/{{room}}
Authorization: Bearer {{sam_token}}
HTTP 403
[Asserts]
jsonpath "$.detail" == "only the person who manages the room can do that"

# for someone outside the room it doesn't exist
DELETE {{url}}/api/rooms/{{room}}
Authorization: Bearer {{lea_token}}
HTTP 404

# deleting something that is no ID is refused
DELETE {{url}}/api/rooms/x
Authorization: Bearer {{karo_token}}
HTTP 422

# karo manages the room and deletes it
DELETE {{url}}/api/rooms/{{room}}
Authorization: Bearer {{karo_token}}
HTTP 204

# deleting it again finds no room
DELETE {{url}}/api/rooms/{{room}}
Authorization: Bearer {{karo_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# deleting a room that was never there gets the same answer
DELETE {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999
Authorization: Bearer {{karo_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# the room isn't in the list anymore
GET {{url}}/api/rooms
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[*].id" not contains "{{room}}"

# nobody can read it anymore
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{sam_token}}
HTTP 404

# the AI has no access anymore
GET {{url}}/api/agent/messages
Authorization: Bearer {{web_token}}
HTTP 401

# the unused code doesn't work anymore
POST {{url}}/api/join
{"code": "{{unused_code}}"}
HTTP 403
