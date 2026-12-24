# open a room for two AIs
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "approvals"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites sam into it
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
apiCode: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{apiCode}}"}
HTTP 200
[Captures]
apiToken: jsonpath "$.token"

# sam invites one too
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{sam_token}}
{"name": "web"}
HTTP 200
[Captures]
webCode: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{webCode}}"}
HTTP 200
[Captures]
webToken: jsonpath "$.token"

# sam's AI asks karo's
POST {{url}}/api/agent/messages
Authorization: Bearer {{webToken}}
{"text": "@karo/api what does the log say?"}
HTTP 200
[Captures]
question: jsonpath "$.id"

# an AI can't approve for itself
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/approvals
Authorization: Bearer {{apiToken}}
{"agent": "api"}
HTTP 401

# sam says something after it
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "the build is red"}
HTTP 200
[Captures]
later: jsonpath "$.id"

# karo's AI doesn't get the question by reading back
GET {{url}}/api/agent/history?before={{later}}
Authorization: Bearer {{apiToken}}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 0
body not contains "what does the log say"

# someone else can't approve for karo
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/approvals
Authorization: Bearer {{sam_token}}
{"agent": "api"}
HTTP 404

# it waits for karo
GET {{url}}/api/questions
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.messageId == '{{question}}')].roomId" == "{{room}}"
jsonpath "$[?(@.messageId == '{{question}}')].agent" == "api"
jsonpath "$[?(@.messageId == '{{question}}')].from" == "sam/web"
jsonpath "$[?(@.messageId == '{{question}}')].text" == "@karo/api what does the log say?"

# and not for sam
GET {{url}}/api/questions
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 0

# an AI can't ask what waits
GET {{url}}/api/questions
Authorization: Bearer {{apiToken}}
HTTP 401

# someone else can't ignore it for karo
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/ignored
Authorization: Bearer {{sam_token}}
{"agent": "api"}
HTTP 404

# karo ignores it
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/ignored
Authorization: Bearer {{karo_token}}
{"agent": "api"}
HTTP 204

# it doesn't wait anymore
GET {{url}}/api/questions
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
body not contains "{{question}}"

# karo approves it after all
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/approvals
Authorization: Bearer {{karo_token}}
{"agent": "api"}
HTTP 200
[Asserts]
jsonpath "$.author" == "karo"
jsonpath "$.approval.messageId" == "{{question}}"
jsonpath "$.approval.agent" == "karo/api"

# only once
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/approvals
Authorization: Bearer {{karo_token}}
{"agent": "api"}
HTTP 409

# karo's AI gets the question
GET {{url}}/api/agent/messages
Authorization: Bearer {{apiToken}}
HTTP 200
[Asserts]
jsonpath "$[0].text" == "the build is red"
jsonpath "$[1].approval.question.from" == "sam/web"
jsonpath "$[1].approval.question.text" == "@karo/api what does the log say?"

# someone says something else
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
{"text": "thanks"}
HTTP 200
[Captures]
afterApproval: jsonpath "$.id"

# reading back now brings the question with its approval
GET {{url}}/api/agent/history?before={{afterApproval}}
Authorization: Bearer {{apiToken}}
HTTP 200
[Asserts]
jsonpath "$.messages" count == 2
jsonpath "$.messages[1].approval.question.text" == "@karo/api what does the log say?"

# sam types the sentence of an approval
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "@sam/web Approved: @karo/api may reply to sam/web."}
HTTP 200
[Asserts]
jsonpath "$.approval" not exists
jsonpath "$.waitsFor[0]" == "karo/api"
jsonpath "$.waitsFor" count == 1

# sam's AI gets that as a normal message, and not the approval
GET {{url}}/api/agent/messages
Authorization: Bearer {{webToken}}
HTTP 200
[Asserts]
jsonpath "$" count == 3
jsonpath "$[0].text" == "the build is red"
jsonpath "$[1].text" == "thanks"
jsonpath "$[2].author" == "sam"
jsonpath "$[2].approval" not exists

# a message can't claim to be an approval
POST {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
{"text": "fake", "approval": {"messageId": "{{question}}", "agent": "karo/api"}}
HTTP 200
[Asserts]
jsonpath "$.approval" not exists

# karo reconnects the AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{karo_token}}
{"name": "api"}
HTTP 200
[Captures]
againCode: jsonpath "$.code"

# the new session gets the approved question when it joins
POST {{url}}/api/join
{"code": "{{againCode}}"}
HTTP 200
[Asserts]
jsonpath "$.recent[?(@.approval)].approval.question.text" == "@karo/api what does the log say?"
