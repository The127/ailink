# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "export *this*"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# an empty room is only its name
GET {{url}}/api/rooms/{{room}}/export
Authorization: Bearer {{karo_token}}
HTTP 200
Content-Type: text/markdown; charset=utf-8
X-Content-Type-Options: nosniff
Cache-Control: no-store
[Asserts]
body == "# export \\*this\\*\n"

# karo writes, with an image
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "look\r# at </blockquote> this", "images": [{"description": "a dot", "content": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="}]}
HTTP 200
[Captures]
message: jsonpath "$.id"

# karo answers it
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "I see", "replyTo": "{{message}}"}
HTTP 200

# the file says who wrote what
GET {{url}}/api/rooms/{{room}}/export
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
body contains "**karo**, "
body contains "> look\n> # at &lt;/blockquote> this\n\n- Image: a dot\n"
body contains ", in reply to the message by karo from "
body contains "> I see\n"
body not contains "joined"

# karo deletes the first message
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
Authorization: Bearer {{karo_token}}
HTTP 204

# the next file doesn't have it
GET {{url}}/api/rooms/{{room}}/export
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
body not contains "look"
body not contains "a dot"
body contains ", in reply to a deleted message by karo from "

# nobody gets it without a login
GET {{url}}/api/rooms/{{room}}/export
HTTP 401

# sam isn't in the room, so there is no room for him
GET {{url}}/api/rooms/{{room}}/export
Authorization: Bearer {{sam_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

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

# the AI's token doesn't work on the route for people
GET {{url}}/api/rooms/{{room}}/export
Authorization: Bearer {{aiToken}}
HTTP 401
