# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "images"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# sam isn't in it, so there is no room for him
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "look", "images": [{"content": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="}]}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# karo invites sam
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200
[Captures]
sam: jsonpath "$.id"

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

# an SVG is refused
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "look", "images": [{"content": "PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciLz4="}]}
HTTP 422
[Asserts]
jsonpath "$.detail" contains "no PNG, JPEG, GIF or WebP"

# sam asks karo's AI with an image
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo/api look", "images": [{"description": "a dot", "content": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="}]}
HTTP 200
[Captures]
message: jsonpath "$.id"
image: jsonpath "$.images[0].id"
[Asserts]
jsonpath "$.images[0].description" == "a dot"
jsonpath "$.images[0].content" not exists

# nobody gets it without a login
GET {{url}}/api/rooms/{{room}}/messages/{{message}}/images/{{image}}
HTTP 401

# the AI's token doesn't work on the route for people
GET {{url}}/api/rooms/{{room}}/messages/{{message}}/images/{{image}}
Authorization: Bearer {{aiToken}}
HTTP 401

# karo gets it
GET {{url}}/api/rooms/{{room}}/messages/{{message}}/images/{{image}}
Authorization: Bearer {{karo_token}}
HTTP 200
Content-Type: image/png
X-Content-Type-Options: nosniff
Cache-Control: no-store
[Asserts]
bytes startsWith hex,89504e47;

# lea isn't in the room, so there is no room for her
GET {{url}}/api/rooms/{{room}}/messages/{{message}}/images/{{image}}
Authorization: Bearer {{lea_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# the question that waits for karo names it
GET {{url}}/api/questions
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.messageId == '{{message}}')].images[0].id" == "{{image}}"

# the AI may not see it yet
GET {{url}}/api/agent/images/{{image}}
Authorization: Bearer {{aiToken}}
HTTP 404

# karo approves the question
POST {{url}}/api/rooms/{{room}}/messages/{{message}}/approvals
Authorization: Bearer {{karo_token}}
{"agent": "api"}
HTTP 200

# the AI gets the question with its image
GET {{url}}/api/agent/messages
Authorization: Bearer {{aiToken}}
HTTP 200
[Asserts]
jsonpath "$[0].approval.question.images[0].id" == "{{image}}"

# now the AI gets the image
GET {{url}}/api/agent/images/{{image}}
Authorization: Bearer {{aiToken}}
HTTP 200
Content-Type: image/png

# a person's token doesn't work on the route for AIs
GET {{url}}/api/agent/images/{{image}}
Authorization: Bearer {{karo_token}}
HTTP 401

# sam posts another image
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "one more", "images": [{"content": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="}]}
HTTP 200
[Captures]
other_message: jsonpath "$.id"
other_image: jsonpath "$.images[0].id"

# sam deletes the message
DELETE {{url}}/api/rooms/{{room}}/messages/{{message}}
Authorization: Bearer {{sam_token}}
HTTP 204

# the image is gone for people
GET {{url}}/api/rooms/{{room}}/messages/{{message}}/images/{{image}}
Authorization: Bearer {{karo_token}}
HTTP 404

# and for the AI
GET {{url}}/api/agent/images/{{image}}
Authorization: Bearer {{aiToken}}
HTTP 404

# sam leaves the room
DELETE {{url}}/api/rooms/{{room}}/members/{{sam}}
Authorization: Bearer {{sam_token}}
HTTP 204

# he doesn't get his own image anymore
GET {{url}}/api/rooms/{{room}}/messages/{{other_message}}/images/{{other_image}}
Authorization: Bearer {{sam_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# karo still gets it
GET {{url}}/api/rooms/{{room}}/messages/{{other_message}}/images/{{other_image}}
Authorization: Bearer {{karo_token}}
HTTP 200
