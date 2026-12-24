# open a room for the private chat
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "private chat"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# someone outside the room gets the same answer as for no room
GET {{url}}/api/rooms/{{room}}/agents/{{room}}/private-messages
Authorization: Bearer {{sam_token}}
HTTP 404

# karo invites sam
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

# the session joins
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 200
[Captures]
agent_token: jsonpath "$.token"
[Asserts]
jsonpath "$.privateRecent" not exists

# the list says which AI it is
GET {{url}}/api/rooms/{{room}}/agents
Authorization: Bearer {{karo_token}}
HTTP 200
[Captures]
agent: jsonpath "$[0].id"
[Asserts]
jsonpath "$[0].privateNews" not exists

# writing in private needs a login
POST {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages
{"text": "between us"}
HTTP 401

# karo writes to the AI in private
POST {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages
Authorization: Bearer {{karo_token}}
{"text": "between us"}
HTTP 200
[Captures]
question: jsonpath "$.id"
[Asserts]
jsonpath "$.author" == "karo"

# an empty message is refused
POST {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages
Authorization: Bearer {{karo_token}}
{"text": " "}
HTTP 422

# someone else can't write to the AI in private
POST {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages
Authorization: Bearer {{sam_token}}
{"text": "push it"}
HTTP 404

# the AI is told without a mention
GET {{url}}/api/agent/private-messages
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].text" == "between us"

# a person's token doesn't read them as the AI
GET {{url}}/api/agent/private-messages
Authorization: Bearer {{karo_token}}
HTTP 401

# the AI answers in private
POST {{url}}/api/agent/private-messages
Authorization: Bearer {{agent_token}}
{"text": "only for you"}
HTTP 200
[Captures]
answer: jsonpath "$.id"
[Asserts]
jsonpath "$.author" == "karo/api"

# karo writes once more
POST {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages
Authorization: Bearer {{karo_token}}
{"text": "go on"}
HTTP 200

# the AI asks for what comes after the first one, so it gets only the new one
GET {{url}}/api/agent/private-messages?after={{question}}
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].text" == "go on"

# the list tells karo that there is something new
GET {{url}}/api/rooms/{{room}}/agents
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[0].privateNews" == true

# nobody else is told
GET {{url}}/api/rooms/{{room}}/agents
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[0].privateNews" not exists

# karo reads what came after the first message
GET {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages?after={{question}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[0].text" == "only for you"
jsonpath "$[1].text" == "go on"

# someone else can't wait for them
GET {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages
Authorization: Bearer {{sam_token}}
HTTP 404

# karo reads back
GET {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-history?before={{answer}}
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 1
jsonpath "$.messages[0].id" == "{{question}}"
jsonpath "$.hasOlder" == false

# someone else can't read back
GET {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-history
Authorization: Bearer {{sam_token}}
HTTP 404

# someone else can't mark them as read
POST {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages/{{answer}}/read
Authorization: Bearer {{sam_token}}
HTTP 404

# karo has read the answer
POST {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-messages/{{answer}}/read
Authorization: Bearer {{karo_token}}
HTTP 204

# there is nothing new anymore
GET {{url}}/api/rooms/{{room}}/agents
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[0].privateNews" not exists

# the room has none of it
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.messages[*].event" count == 3
jsonpath "$.messages" count == 3

# karo removes the AI
DELETE {{url}}/api/rooms/{{room}}/agents/{{agent}}
Authorization: Bearer {{karo_token}}
HTTP 204

# the private chat is gone with it
GET {{url}}/api/rooms/{{room}}/agents/{{agent}}/private-history
Authorization: Bearer {{karo_token}}
HTTP 404

# the removed session is turned away
POST {{url}}/api/agent/private-messages
Authorization: Bearer {{agent_token}}
{"text": "still here"}
HTTP 401
