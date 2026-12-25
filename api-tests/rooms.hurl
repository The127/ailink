# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "  login fails  "}
HTTP 200
[Captures]
room: jsonpath "$.id"
[Asserts]
jsonpath "$.name" == "login fails"
jsonpath "$.openedBy" == "karo"
jsonpath "$.closedBy" not exists

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

# it shows in the list of everyone who is in it
GET {{url}}/api/rooms
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[*].id" contains "{{room}}"

# everyone in a room can rename it
PUT {{url}}/api/rooms/{{room}}/name
Authorization: Bearer {{sam_token}}
{"name": "  the disk is full  ", "seenName": "login fails"}
HTTP 200
[Asserts]
jsonpath "$.id" == "{{room}}"
jsonpath "$.name" == "the disk is full"

# someone who still sees the old name is refused
PUT {{url}}/api/rooms/{{room}}/name
Authorization: Bearer {{karo_token}}
{"name": "the cookie is gone", "seenName": "login fails"}
HTTP 409
[Asserts]
jsonpath "$.detail" == "the room has another name by now"

# the list shows the new name
GET {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].name" == "the disk is full"

# saving the same name again changes nothing
PUT {{url}}/api/rooms/{{room}}/name
Authorization: Bearer {{karo_token}}
{"name": "the disk is full", "seenName": "the disk is full"}
HTTP 200

# a blank new name is refused
PUT {{url}}/api/rooms/{{room}}/name
Authorization: Bearer {{karo_token}}
{"name": "  ", "seenName": "the disk is full"}
HTTP 422

# renaming a room that isn't there
PUT {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/name
Authorization: Bearer {{karo_token}}
{"name": "the disk is full", "seenName": "login fails"}
HTTP 404

# everyone in a room can close it
POST {{url}}/api/rooms/{{room}}/closed
Authorization: Bearer {{sam_token}}
HTTP 200
[Captures]
closed_at: jsonpath "$.closedAt"
[Asserts]
jsonpath "$.id" == "{{room}}"
jsonpath "$.closedBy" == "sam"

# closing it again keeps who closed it first and when
POST {{url}}/api/rooms/{{room}}/closed
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.closedBy" == "sam"
jsonpath "$.closedAt" == "{{closed_at}}"

# a closed room is still in the list
GET {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].closedBy" == "sam"

# opening it again forgets who closed it
DELETE {{url}}/api/rooms/{{room}}/closed
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.id" == "{{room}}"
jsonpath "$.closedBy" not exists
jsonpath "$.closedAt" not exists

# opening an open room changes nothing
DELETE {{url}}/api/rooms/{{room}}/closed
Authorization: Bearer {{karo_token}}
HTTP 200

# closing a room that isn't there
POST {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/closed
Authorization: Bearer {{karo_token}}
HTTP 404

# opening a room that isn't there
DELETE {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/closed
Authorization: Bearer {{karo_token}}
HTTP 404

# the author comes from the login, not from the body
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "hi", "author": "karo"}
HTTP 200
[Asserts]
jsonpath "$.author" == "sam"

# the thread is read from a message on
GET {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 4
jsonpath "$[0].event" == "joined"
jsonpath "$[0].author" == "karo"
jsonpath "$[1].event" == "joined"
jsonpath "$[1].author" == "sam"
jsonpath "$[2].event" == "renamed"
jsonpath "$[2].author" == "sam"
jsonpath "$[2].text" == ""
jsonpath "$[3].text" == "hi"

# the newest part of the thread
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{karo_token}}
HTTP 200
[Captures]
newest: jsonpath "$.messages[3].id"
oldest: jsonpath "$.messages[0].id"
[Asserts]
jsonpath "$.messages" count == 4
jsonpath "$.messages[3].text" == "hi"
jsonpath "$.hasOlder" == false

# the part before a message
GET {{url}}/api/rooms/{{room}}/history?before={{newest}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 3
jsonpath "$.messages[0].id" == "{{oldest}}"
jsonpath "$.hasOlder" == false

# there is nothing before the oldest message
GET {{url}}/api/rooms/{{room}}/history?before={{oldest}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 0
jsonpath "$.hasOlder" == false

# the part before something that is no ID is refused
GET {{url}}/api/rooms/{{room}}/history?before=1
Authorization: Bearer {{karo_token}}
HTTP 422

# the part before a message that isn't in the room
GET {{url}}/api/rooms/{{room}}/history?before=01a3f2c0-0000-7000-8000-000000000999
Authorization: Bearer {{karo_token}}
HTTP 404

# the history of a room that isn't there
GET {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/history
Authorization: Bearer {{karo_token}}
HTTP 404

# a blank room name is refused
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "  "}
HTTP 422

# a blank message is refused
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": " \n "}
HTTP 422

# something that is not JSON is refused
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
`hello`
HTTP 400

# a room number that is no number is refused
GET {{url}}/api/rooms/x/messages
Authorization: Bearer {{karo_token}}
HTTP 422

# without after, the thread is read from the start
GET {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 4

# something that is no ID is refused
GET {{url}}/api/rooms/{{room}}/messages?after=1
Authorization: Bearer {{karo_token}}
HTTP 422

# posting to a room that isn't there
POST {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/messages
Authorization: Bearer {{karo_token}}
{"text": "hi"}
HTTP 404

# reading a room that isn't there
GET {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/messages
Authorization: Bearer {{karo_token}}
HTTP 404

# a field that doesn't exist is ignored
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "a newer program", "unknown": true}
HTTP 200

# the description of the API needs no login
GET {{url}}/api/openapi.json
HTTP 200
[Asserts]
jsonpath "$.paths['/api/rooms']" exists
