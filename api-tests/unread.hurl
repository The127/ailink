# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "unread messages"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

# sam writes in it
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "since when?"}
HTTP 200
[Captures]
first: jsonpath "$.id"

# sam writes again
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "and for whom?"}
HTTP 200
[Captures]
second: jsonpath "$.id"

# the list marks the room for someone who hasn't read it
GET {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].unread" == true

# the author's own messages don't count
GET {{url}}/api/rooms
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].unread" not exists

# read up to the first message
POST {{url}}/api/rooms/{{room}}/messages/{{first}}/read
Authorization: Bearer {{karo_token}}
HTTP 204

# the newest part of the thread names the first message that is unread
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.firstUnreadId" == "{{second}}"

# read up to the last message
POST {{url}}/api/rooms/{{room}}/messages/{{second}}/read
Authorization: Bearer {{karo_token}}
HTTP 204

# an older message doesn't move the read position back
POST {{url}}/api/rooms/{{room}}/messages/{{first}}/read
Authorization: Bearer {{karo_token}}
HTTP 204

# the mark is gone
GET {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].unread" not exists

# nothing is unread in the thread
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.firstUnreadId" not exists

# reading up to a message that isn't in the room
POST {{url}}/api/rooms/{{room}}/messages/01a3f2c0-0000-7000-8000-000000000999/read
Authorization: Bearer {{karo_token}}
HTTP 404

# reading up to something that is no ID
POST {{url}}/api/rooms/{{room}}/messages/1/read
Authorization: Bearer {{karo_token}}
HTTP 422
