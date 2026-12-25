# karo opens a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "suggested people"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# and another one, that he shares with others
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "shared with others"}
HTTP 200
[Captures]
shared: jsonpath "$.id"

# someone is in the shared room
POST {{url}}/api/rooms/{{shared}}/members
Authorization: Bearer {{karo_token}}
{"username": "suggested-friend"}
HTTP 200
[Captures]
friend: jsonpath "$.id"

# sam is in it too
POST {{url}}/api/rooms/{{shared}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

# suggesting people needs a login
GET {{url}}/api/rooms/{{room}}/suggested-people
HTTP 401

# sam isn't in the room, so it doesn't exist for him
GET {{url}}/api/rooms/{{room}}/suggested-people
Authorization: Bearer {{sam_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# a room that doesn't exist answers the same
GET {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000001/suggested-people
Authorization: Bearer {{sam_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# karo is suggested both, but not himself
GET {{url}}/api/rooms/{{room}}/suggested-people
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.username == 'suggested-friend')].username" == "suggested-friend"
jsonpath "$[?(@.username == 'sam')].username" == "sam"
jsonpath "$[?(@.username == 'karo')]" not exists

# he invites sam
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

# the friend leaves the shared room
DELETE {{url}}/api/rooms/{{shared}}/members/{{friend}}
Authorization: Bearer {{karo_token}}
HTTP 204

# neither is suggested anymore
GET {{url}}/api/rooms/{{room}}/suggested-people
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.username == 'suggested-friend')]" not exists
jsonpath "$[?(@.username == 'sam')]" not exists
