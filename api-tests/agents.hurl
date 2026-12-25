# open a room for the AI
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "agents"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200

# a name with a slash is refused
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "a/b"}
HTTP 422

# inviting needs a login
POST {{url}}/api/rooms/{{room}}/invites
{"name": "api"}
HTTP 401

# inviting into a room that isn't there
POST {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/invites
Authorization: Bearer {{karo_token}}
{"name": "api"}
HTTP 404

# karo invites an AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api"}
HTTP 200
[Captures]
code: jsonpath "$.code"

# a wrong code is refused
POST {{url}}/api/join
{"code": "ABCD-EFGH"}
HTTP 403

# the session joins with the code, from a program that is older than every release
POST {{url}}/api/join
Ailink-Version: 0.0.1
{"code": "{{code}}"}
HTTP 200
[Captures]
agent_token: jsonpath "$.token"
[Asserts]
jsonpath "$.firstMessageId" == "00000000-0000-0000-0000-000000000000"
jsonpath "$.name" == "karo/api"
jsonpath "$.room.name" == "agents"
jsonpath "$.importSummary" not exists

# the code works once
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 403

# its owner lets everyone in this room ask it
PATCH {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{karo_token}}
{"otherPeople": "answer-everyone"}
HTTP 204

# a person asks the AI
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo/api why?"}
HTTP 200
[Captures]
question: jsonpath "$.id"

# the AI is told
GET {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$[0].author" == "sam"

# the person asks more
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@karo/api and since when?"}
HTTP 200

# the AI asks for what comes after the first question, so it got that one
GET {{url}}/api/agent/messages?after={{question}}
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 1

# the room says which question the AI got
GET {{url}}/api/rooms/{{room}}/agents
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[0].gotMessageIds" count == 1
jsonpath "$[0].gotMessageIds[0]" == "{{question}}"

# the AI answers as itself
POST {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
{"text": "a unit is wrong"}
HTTP 200
[Asserts]
jsonpath "$.author" == "karo/api"

# the room lists the AI as listening, with nothing left to answer
GET {{url}}/api/rooms/{{room}}/agents
Authorization: Bearer {{sam_token}}
HTTP 200
[Captures]
agent: jsonpath "$[0].id"
[Asserts]
jsonpath "$[0].name" == "api"
jsonpath "$[0].connected" == true
jsonpath "$[0].gotMessageIds" not exists

# someone says something
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "it works again"}
HTTP 200
[Captures]
last: jsonpath "$.id"

# the AI reads back from there, with its own answer
GET {{url}}/api/agent/history?before={{last}}
Authorization: Bearer {{agent_token}}
HTTP 200
[Captures]
first: jsonpath "$.firstMessageId"
[Asserts]
jsonpath "$.messages" count == 3
jsonpath "$.messages[0].text" == "@karo/api why?"
jsonpath "$.messages[2].author" == "karo/api"
jsonpath "$.messages[0].waitsFor" not exists
jsonpath "$.hasOlder" == false

# there is nothing before that
GET {{url}}/api/agent/history?before={{first}}
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 0
jsonpath "$.hasOlder" == false

# the AI has to say where to start
GET {{url}}/api/agent/history
Authorization: Bearer {{agent_token}}
HTTP 422

# a message that isn't there
GET {{url}}/api/agent/history?before=01a3f2c0-0000-7000-8000-000000000999
Authorization: Bearer {{agent_token}}
HTTP 404

# a person's token doesn't read back as the AI
GET {{url}}/api/agent/history?before={{last}}
Authorization: Bearer {{karo_token}}
HTTP 401

# an AI token does not open a person's door
GET {{url}}/api/rooms
Authorization: Bearer {{agent_token}}
HTTP 401

# a person's token does not open the AI's door
POST {{url}}/api/agent/messages
Authorization: Bearer {{karo_token}}
{"text": "as the AI"}
HTTP 401
[Asserts]
header "Ailink-Refusal" not exists

# only the owner removes the AI
DELETE {{url}}/api/rooms/{{room}}/agents/{{agent}}
Authorization: Bearer {{sam_token}}
HTTP 404

# the owner removes it
DELETE {{url}}/api/rooms/{{room}}/agents/{{agent}}
Authorization: Bearer {{karo_token}}
HTTP 204

# the thread says who joined and left
GET {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.event)].author" count == 4
jsonpath "$[0].author" == "karo"
jsonpath "$[0].event" == "joined"
jsonpath "$[1].author" == "sam"
jsonpath "$[1].event" == "joined"
jsonpath "$[2].author" == "karo/api"
jsonpath "$[2].event" == "joined"
jsonpath "$[7].author" == "karo/api"
jsonpath "$[7].event" == "left"

# a message can't claim to be an event
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "karo/api left", "event": "left", "author": "karo/api"}
HTTP 200
[Asserts]
jsonpath "$.event" not exists
jsonpath "$.author" == "sam"

# the removed session can't read back
GET {{url}}/api/agent/history?before={{last}}
Authorization: Bearer {{agent_token}}
HTTP 401

# the removed session is turned away
POST {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
{"text": "still here"}
HTTP 401
[Asserts]
header "Ailink-Refusal" not exists

# open a room for an AI in the middle of a task
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "summary"}
HTTP 200
[Captures]
summary_room: jsonpath "$.id"

# the choice of a summary is yes or no
POST {{url}}/api/rooms/{{summary_room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api", "importSummary": "please"}
HTTP 422

# karo invites the AI and chooses a summary
POST {{url}}/api/rooms/{{summary_room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api", "importSummary": true}
HTTP 200
[Captures]
summary_code: jsonpath "$.code"

# the session is told on joining
POST {{url}}/api/join
{"code": "{{summary_code}}"}
HTTP 200
[Asserts]
jsonpath "$.importSummary" == true

# karo chooses it again for the same AI
POST {{url}}/api/rooms/{{summary_room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api", "importSummary": true}
HTTP 200
[Captures]
summary_code: jsonpath "$.code"

# the AI reconnects, so it isn't told to post one
POST {{url}}/api/join
{"code": "{{summary_code}}"}
HTTP 200
[Asserts]
jsonpath "$.importSummary" not exists
