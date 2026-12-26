# Lea owns the AI here, because the files run at once and her choice for every
# room would change what the other files expect of karo's.

# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{lea_token}}
{"name": "settings"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# lea invites sam into it
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{lea_token}}
{"username": "sam"}
HTTP 200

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
PATCH {{url}}/api/settings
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
PATCH {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "ask-first"}
HTTP 204

# the room's choice is stored
GET {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" == "ask-first"

# sam doesn't see it, because he only reads his own
GET {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" not exists

# it wins
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@lea/api once more?"}
HTTP 200
[Asserts]
jsonpath "$.waitsFor[0]" == "lea/api"

# the room follows the choice for every room again
PATCH {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": null}
HTTP 204

# so sam gets through
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@lea/api finally?"}
HTTP 200
[Asserts]
jsonpath "$.waitsFor" not exists

# a request that changes nothing in the room is refused
PATCH {{url}}/api/rooms/{{room}}/settings
Authorization: Bearer {{lea_token}}
{}
HTTP 422

# a choice that doesn't exist is refused
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "nobody"}
HTTP 422

# choosing for a room that isn't there
PATCH {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "ask-first"}
HTTP 404

# an AI can't open itself to everyone
PATCH {{url}}/api/settings
Authorization: Bearer {{agent_token}}
{"otherPeople": "answer-everyone"}
HTTP 401

# nor in its room
PATCH {{url}}/api/rooms/{{room}}/settings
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
PATCH {{url}}/api/settings
Authorization: Bearer {{agent_token}}
{"autoModeWarningHidden": true}
HTTP 401

# nor where it reads the setting
PATCH {{url}}/api/agent/settings
Authorization: Bearer {{agent_token}}
{"autoModeWarningHidden": true}
HTTP 404

# sam turns off his own warning
PATCH {{url}}/api/settings
Authorization: Bearer {{sam_token}}
{"autoModeWarningHidden": true}
HTTP 204

# which changes nothing for lea's AI
GET {{url}}/api/agent/settings
Authorization: Bearer {{agent_token}}
HTTP 200
[Asserts]
jsonpath "$.autoModeWarningHidden" == false

# lea turns hers off
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"autoModeWarningHidden": true}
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
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{}
HTTP 422

# a person's login doesn't work where the AI reads
GET {{url}}/api/agent/settings
Authorization: Bearer {{lea_token}}
HTTP 401

# lea opens a room where her AIs work together
POST {{url}}/api/rooms
Authorization: Bearer {{lea_token}}
{"name": "own AIs"}
HTTP 200
[Captures]
talk_room: jsonpath "$.id"

# lea invites sam into it
POST {{url}}/api/rooms/{{talk_room}}/members
Authorization: Bearer {{lea_token}}
{"username": "sam"}
HTTP 200

# she invites her first AI
POST {{url}}/api/rooms/{{talk_room}}/invites
Authorization: Bearer {{lea_token}}
{"name": "ci"}
HTTP 200
[Captures]
ci_code: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{ci_code}}"}
HTTP 200
[Captures]
ci_token: jsonpath "$.token"

# she invites her second AI
POST {{url}}/api/rooms/{{talk_room}}/invites
Authorization: Bearer {{lea_token}}
{"name": "web"}
HTTP 200
[Captures]
web_code: jsonpath "$.code"

# it joins too
POST {{url}}/api/join
{"code": "{{web_code}}"}
HTTP 200
[Captures]
web_token: jsonpath "$.token"

# her AIs can't talk without her at first
GET {{url}}/api/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.ownAgentsTalk" == false

# they could send each other 10 messages in a row
GET {{url}}/api/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.ownAgentsTalkLimit" == 10

# an AI can't raise that number
PATCH {{url}}/api/settings
Authorization: Bearer {{ci_token}}
{"ownAgentsTalkLimit": 100}
HTTP 401

# lea lowers it to one
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalkLimit": 1}
HTTP 204

# a number that is too small is refused
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalkLimit": 0}
HTTP 422

# so is one that is too large
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalkLimit": 101}
HTTP 422

# an AI can't allow it
PATCH {{url}}/api/settings
Authorization: Bearer {{ci_token}}
{"ownAgentsTalk": true}
HTTP 401

# nor in its room
PATCH {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{ci_token}}
{"ownAgentsTalk": true}
HTTP 401

# nor by clearing the choice for its room
PATCH {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{ci_token}}
{"ownAgentsTalk": null}
HTTP 401

# lea allows it in every room
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalk": true}
HTTP 204

# it is stored, and her other settings stay as they were
GET {{url}}/api/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.ownAgentsTalk" == true
jsonpath "$.ownAgentsTalkLimit" == 1
jsonpath "$.autoModeWarningHidden" == true
jsonpath "$.otherPeople" == "answer-everyone"

# it is only lea's
GET {{url}}/api/settings
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$.ownAgentsTalk" == false
jsonpath "$.ownAgentsTalkLimit" == 10

# the AI isn't told what lea chose
GET {{url}}/api/agent/settings
Authorization: Bearer {{ci_token}}
HTTP 200
[Asserts]
jsonpath "$.ownAgentsTalk" not exists
jsonpath "$.ownAgentsTalkLimit" not exists

# the first AI asks the second one
POST {{url}}/api/agent/messages
Authorization: Bearer {{ci_token}}
{"text": "@lea/web is it green?"}
HTTP 200
[Captures]
green: jsonpath "$.id"

# which gets it without an approval, as the words of the first one
GET {{url}}/api/agent/messages
Authorization: Bearer {{web_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].author" == "lea/ci"
jsonpath "$[0].text" == "@lea/web is it green?"
jsonpath "$[0].approval" not exists

# lea sees that it went through
GET {{url}}/api/rooms/{{talk_room}}/history
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.messages[?(@.id == '{{green}}')].letThroughTo[0]" == "lea/web"

# sam doesn't
GET {{url}}/api/rooms/{{talk_room}}/history
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$.messages[*].letThroughTo" not exists

# one message was all, so the answer waits for lea
POST {{url}}/api/agent/messages
Authorization: Bearer {{web_token}}
{"text": "@lea/ci yes"}
HTTP 200
[Captures]
yes: jsonpath "$.id"

# she finds it among her questions
GET {{url}}/api/questions
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.messageId == '{{yes}}')].from" == "lea/web"

# and sees that it waits because of the limit
GET {{url}}/api/rooms/{{talk_room}}/history
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.messages[?(@.id == '{{yes}}')].overLimitFor[0]" == "lea/ci"

# sam doesn't see that either
GET {{url}}/api/rooms/{{talk_room}}/history
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$.messages[*].overLimitFor" not exists

# in this room lea wants to be asked
PATCH {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalk": false}
HTTP 204

# the room's choice is stored, and who can ask her AIs there isn't set by it
GET {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.ownAgentsTalk" == false
jsonpath "$.otherPeople" not exists

# it wins
POST {{url}}/api/agent/messages
Authorization: Bearer {{ci_token}}
{"text": "@lea/web and now?"}
HTTP 200
[Captures]
now: jsonpath "$.id"

# so the message waits for lea
GET {{url}}/api/questions
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.messageId == '{{now}}')].from" == "lea/ci"
jsonpath "$[?(@.messageId == '{{green}}')]" not exists

# the room follows the choice for every room again
PATCH {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalk": null}
HTTP 204

# it has no choice of its own anymore
GET {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.ownAgentsTalk" not exists

# lea chooses both for the room in one request
PATCH {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{lea_token}}
{"otherPeople": "answer-everyone", "ownAgentsTalk": false}
HTTP 204

# she takes back only one of them
PATCH {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalk": null}
HTTP 204

# the other one stays
GET {{url}}/api/rooms/{{talk_room}}/settings
Authorization: Bearer {{lea_token}}
HTTP 200
[Asserts]
jsonpath "$.otherPeople" == "answer-everyone"
jsonpath "$.ownAgentsTalk" not exists

# choosing for a room that isn't there
PATCH {{url}}/api/rooms/01a3f2c0-0000-7000-8000-000000000999/settings
Authorization: Bearer {{lea_token}}
{"ownAgentsTalk": true}
HTTP 404

# a request that names no setting is refused
PATCH {{url}}/api/settings
Authorization: Bearer {{lea_token}}
{"owner": "sam"}
HTTP 422
