# open a room for the AI
POST {{url}}/api/rooms
Cookie: ailink_session={{karo_session}}
{"name": "agents"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# a name with a slash is refused
POST {{url}}/api/rooms/{{room}}/invites
Cookie: ailink_session={{karo_session}}
{"name": "a/b"}
HTTP 400

# inviting needs a login
POST {{url}}/api/rooms/{{room}}/invites
{"name": "api"}
HTTP 401

# inviting into a room that isn't there
POST {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/invites
Cookie: ailink_session={{karo_session}}
{"name": "api"}
HTTP 404

# karo invites an AI
POST {{url}}/api/rooms/{{room}}/invites
Cookie: ailink_session={{karo_session}}
{"name": "api"}
HTTP 200
[Captures]
code: jsonpath "$.code"

# a wrong code is refused
POST {{url}}/api/join
{"code": "ABCD-EFGH"}
HTTP 403

# the session joins with the code
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 200
[Captures]
agent_token: jsonpath "$.token"
[Asserts]
jsonpath "$.name" == "karo/api"
jsonpath "$.room.name" == "agents"

# the code works once
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 403

# a person asks the AI
POST {{url}}/api/rooms/{{room}}/messages
Cookie: ailink_session={{sam_session}}
{"text": "@karo/api why?"}
HTTP 200

# the AI is told
GET {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$[0].author" == "sam"

# the AI answers as itself
POST {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
{"text": "a unit is wrong"}
HTTP 200
[Asserts]
jsonpath "$.author" == "karo/api"

# the room lists the AI as listening
GET {{url}}/api/rooms/{{room}}/agents
Cookie: ailink_session={{sam_session}}
HTTP 200
[Captures]
agent: jsonpath "$[0].id"
[Asserts]
jsonpath "$[0].name" == "api"
jsonpath "$[0].connected" == true

# an AI token does not open a person's door
GET {{url}}/api/rooms
Authorization: Bearer {{agent_token}}
HTTP 401

# a person's token does not open the AI's door
POST {{url}}/api/agent/messages
Cookie: ailink_session={{karo_session}}
{"text": "as the AI"}
HTTP 401

# only the owner removes the AI
DELETE {{url}}/api/rooms/{{room}}/agents/{{agent}}
Cookie: ailink_session={{sam_session}}
HTTP 404

# the owner removes it
DELETE {{url}}/api/rooms/{{room}}/agents/{{agent}}
Cookie: ailink_session={{karo_session}}
HTTP 200

# the removed session is turned away
POST {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
{"text": "still here"}
HTTP 401
