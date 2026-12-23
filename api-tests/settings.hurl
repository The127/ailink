# Lea owns the AI here, because the files run at once and her choice for every
# room would change what the other files expect of karo's.

# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{lea_token}}
{"name": "settings"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# someone who never chose is asked first
GET {{url}}/api/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" == "ask-first"
jsonpath "$.autoModeWarningHidden" == false

# the room has no choice of its own
GET {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" not exists

# lea invites an AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{lea_token}}
{"name": "api"}
HTTP 200
[Captures]
code: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 200
[Captures]
agent_token: jsonpath "$.token"

# sam asks it, and is told that the message waits
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@lea/api tell me a joke"}
HTTP 200
[Captures]
joke: jsonpath "$.id"
[Asserts]
jsonpath "$.waitsFor[0]" == "lea/api"

# nobody else is told
GET {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{joke}}')].author" == "sam"
jsonpath "$[*].waitsFor" not exists

# it waits for lea
GET {{url}}/api/questions
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.messageId == '{{joke}}')].from" == "sam"

# lea lets everyone through from now on
PUT {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "answer-everyone"}
HTTP 204

# the choice is stored
GET {{url}}/api/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" == "answer-everyone"

# and is only lea's
GET {{url}}/api/settings
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" == "ask-first"

# sam asks again
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@lea/api and now?"}
HTTP 200
[Asserts]
jsonpath "$.waitsFor" not exists

# the AI gets the second message, and still not the first one
GET {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].text" == "@lea/api and now?"

# lea approves the first one
POST {{url}}/api/rooms/{{room}}/messages/{{joke}}/approvals
Authorization: Bearer {{lea_token}}
{"agent": "api"}
HTTP 200

# the AI gets it with the name of who wrote it
GET {{url}}/api/agent/messages
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$[1].author" == "lea"
jsonpath "$[1].approval.question.from" == "sam"
jsonpath "$[1].approval.question.text" == "@lea/api tell me a joke"

# in this room lea wants to be asked after all
PUT {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "ask-first"}
HTTP 204

# the room's choice is stored
GET {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" == "ask-first"

# it wins
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@lea/api once more?"}
HTTP 200
[Asserts]
jsonpath "$.waitsFor[0]" == "lea/api"

# the room follows the choice for every room again
DELETE {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
HTTP 204

# so sam gets through
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@lea/api finally?"}
HTTP 200
[Asserts]
jsonpath "$.waitsFor" not exists

# a choice that doesn't exist is refused
PUT {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "nobody"}
HTTP 422

# choosing for a room that isn't there
PUT {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "ask-first"}
HTTP 404

# an AI can't open itself to everyone
PUT {{url}}/api/settings
Authorization: Bearer {{agent_token}}
{"otherPeople": "answer-everyone"}
HTTP 401

# nor in its room
PUT {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{agent_token}}
{"otherPeople": "answer-everyone"}
HTTP 401

# the AI reads that lea is warned about auto mode, and nothing else of her settings
GET {{url}}/api/agent/settings
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$.autoModeWarningHidden" == false
jsonpath "$.otherPeople" not exists

# the AI can't turn the warning off
PUT {{url}}/api/settings/auto-mode-warning
Authorization: Bearer {{agent_token}}
{"hidden": true}
HTTP 401

# nor where it reads the setting
PUT {{url}}/api/agent/settings
Authorization: Bearer {{agent_token}}
{"autoModeWarningHidden": true}
HTTP 404

# sam turns off his own warning
PUT {{url}}/api/settings/auto-mode-warning
Authorization: Bearer {{sam_token}}
{"hidden": true}
HTTP 204

# which changes nothing for lea's AI
GET {{url}}/api/agent/settings
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$.autoModeWarningHidden" == false

# lea turns hers off
PUT {{url}}/api/settings/auto-mode-warning
Authorization: Bearer {{lea_token}}
{"hidden": true}
HTTP 204

# her AI reads it right away
GET {{url}}/api/agent/settings
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$.autoModeWarningHidden" == true

# it is stored, and who can ask her AIs stays as it was
GET {{url}}/api/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.autoModeWarningHidden" == true
jsonpath "$.otherPeople" == "answer-everyone"

# a request that doesn't say what to choose is refused
PUT {{url}}/api/settings/auto-mode-warning
Authorization: Bearer {{lea_token}}
{}
HTTP 422

# a person's login doesn't work where the AI reads
GET {{url}}/api/agent/settings
Authorization: Bearer {{lea_token}}
HTTP 401
