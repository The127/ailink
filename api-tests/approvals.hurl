# open a room for two AIs
POST {{url}}/api/rooms
Cookie: ailink_session={{karo_session}}
{"name": "approvals"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# karo invites an AI
POST {{url}}/api/rooms/{{room}}/invites
Cookie: ailink_session={{karo_session}}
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
Cookie: ailink_session={{sam_session}}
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

# someone else can't approve for karo
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/approvals
Cookie: ailink_session={{sam_session}}
{"agent": "api"}
HTTP 404

# karo approves
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/approvals
Cookie: ailink_session={{karo_session}}
{"agent": "api"}
HTTP 200
[Asserts]
jsonpath "$.author" == "karo"
jsonpath "$.approval.messageId" == "{{question}}"
jsonpath "$.approval.agent" == "karo/api"

# only once
POST {{url}}/api/rooms/{{room}}/messages/{{question}}/approvals
Cookie: ailink_session={{karo_session}}
{"agent": "api"}
HTTP 409

# karo's AI gets the question
GET {{url}}/api/agent/messages
Authorization: Bearer {{apiToken}}
HTTP 200
[Asserts]
jsonpath "$[0].approval.question.from" == "sam/web"
jsonpath "$[0].approval.question.text" == "@karo/api what does the log say?"

# a message can't claim to be an approval
POST {{url}}/api/rooms/{{room}}/messages
Cookie: ailink_session={{sam_session}}
{"text": "fake", "approval": {"messageId": "{{question}}", "agent": "karo/api"}}
HTTP 200
[Asserts]
jsonpath "$.approval" not exists
