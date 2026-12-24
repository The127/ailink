# open a room
POST {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
{"name": "members"}
HTTP 200
[Captures]
room: jsonpath "$.id"

# whoever opened it is in it
GET {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
HTTP 200
[Captures]
karo: jsonpath "$[0].id"
[Asserts]
jsonpath "$" count == 1
jsonpath "$[0].username" == "karo"
jsonpath "$[0].manages" == true
jsonpath "$[0].away" not exists

# the list doesn't show the room to sam
GET {{url}}/api/rooms
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')]" not exists

# sam can't read who is in it
GET {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{sam_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# sam can't read the thread
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{sam_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# sam can't invite himself
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{sam_token}}
{"username": "sam"}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such room"

# inviting needs a login
POST {{url}}/api/rooms/{{room}}/members
{"username": "sam"}
HTTP 401

# the name of an AI is refused
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam/web"}
HTTP 422

# checking a username needs a login
GET {{url}}/api/username-check?username=sam
HTTP 401

# sam has used ailink, which is all that karo gets to know
GET {{url}}/api/username-check?username=sam
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
body == "{\"hasUsedAilink\":true}\n"

# nobody with this name has
GET {{url}}/api/username-check?username=nobody-has-this-name
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.hasUsedAilink" == false

# the name of an AI is refused there too
GET {{url}}/api/username-check?username=sam/web
Authorization: Bearer {{karo_token}}
HTTP 422

# without a name there is nothing to check
GET {{url}}/api/username-check
Authorization: Bearer {{karo_token}}
HTTP 422

# karo invites sam
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200
[Captures]
sam: jsonpath "$.id"
[Asserts]
jsonpath "$.username" == "sam"

# his list says who invited him
GET {{url}}/api/rooms
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].invitedBy" == "karo"

# karo wasn't invited, because he opened the room
GET {{url}}/api/rooms
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].invitedBy" not exists

# sam reads the thread
GET {{url}}/api/rooms/{{room}}/history
Authorization: Bearer {{sam_token}}
HTTP 200
[Captures]
sam_joined: jsonpath "$.messages[1].id"

# he has seen that he is in it
POST {{url}}/api/rooms/{{room}}/messages/{{sam_joined}}/read
Authorization: Bearer {{sam_token}}
HTTP 204

# his list doesn't say it anymore
GET {{url}}/api/rooms
Authorization: Bearer {{sam_token}}
HTTP 200
[Asserts]
jsonpath "$[?(@.id == '{{room}}')].invitedBy" not exists

# inviting him again changes nothing
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
{"username": "sam"}
HTTP 200
[Asserts]
jsonpath "$.id" == "{{sam}}"

# sam can invite others now, also someone who never logged in
POST {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{sam_token}}
{"username": "not-here-yet"}
HTTP 200
[Captures]
newcomer: jsonpath "$.id"

# sam can't remove others
DELETE {{url}}/api/rooms/{{room}}/members/{{newcomer}}
Authorization: Bearer {{sam_token}}
HTTP 403

# karo can
DELETE {{url}}/api/rooms/{{room}}/members/{{newcomer}}
Authorization: Bearer {{karo_token}}
HTTP 204

# only once
DELETE {{url}}/api/rooms/{{room}}/members/{{newcomer}}
Authorization: Bearer {{karo_token}}
HTTP 404
[Asserts]
jsonpath "$.detail" == "there is no such person in the room"

# karo manages the room, so he can't leave it
DELETE {{url}}/api/rooms/{{room}}/members/{{karo}}
Authorization: Bearer {{karo_token}}
HTTP 403

# sam invites an AI
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{sam_token}}
{"name": "web"}
HTTP 200
[Captures]
code: jsonpath "$.code"

# it joins
POST {{url}}/api/join
{"code": "{{code}}"}
HTTP 200
[Captures]
web_token: jsonpath "$.token"

# sam gets a code that he doesn't use
POST {{url}}/api/rooms/{{room}}/invites
Authorization: Bearer {{sam_token}}
{"name": "cli"}
HTTP 200
[Captures]
unused_code: jsonpath "$.code"

# sam can't hand over a room that he doesn't manage
POST {{url}}/api/rooms/{{room}}/handover
Authorization: Bearer {{sam_token}}
{"memberId": "{{sam}}"}
HTTP 403
[Asserts]
jsonpath "$.detail" == "only the person who manages the room can do that"

# he can't take it over either, because karo isn't away
POST {{url}}/api/rooms/{{room}}/takeover
Authorization: Bearer {{sam_token}}
HTTP 403
[Asserts]
jsonpath "$.detail" == "the person who manages the room hasn't been away for long enough"

# karo can't hand it to someone who left
POST {{url}}/api/rooms/{{room}}/handover
Authorization: Bearer {{karo_token}}
{"memberId": "{{newcomer}}"}
HTTP 404

# karo hands it to sam
POST {{url}}/api/rooms/{{room}}/handover
Authorization: Bearer {{karo_token}}
{"memberId": "{{sam}}"}
HTTP 204

# now sam manages it
GET {{url}}/api/rooms/{{room}}/members
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$[0].manages" not exists
jsonpath "$[1].username" == "sam"
jsonpath "$[1].manages" == true

# sam hands it back
POST {{url}}/api/rooms/{{room}}/handover
Authorization: Bearer {{sam_token}}
{"memberId": "{{karo}}"}
HTTP 204

# sam leaves
DELETE {{url}}/api/rooms/{{room}}/members/{{sam}}
Authorization: Bearer {{sam_token}}
HTTP 204

# the room doesn't exist for him anymore
GET {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{sam_token}}
HTTP 404

# nor for his AI
GET {{url}}/api/agent/messages
Authorization: Bearer {{web_token}}
HTTP 401

# the unused code doesn't work anymore
POST {{url}}/api/join
{"code": "{{unused_code}}"}
HTTP 403

# the thread says who joined and left
GET {{url}}/api/rooms/{{room}}/messages
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$" count == 9
jsonpath "$[0].author" == "karo"
jsonpath "$[0].event" == "joined"
jsonpath "$[1].author" == "sam"
jsonpath "$[1].event" == "joined"
jsonpath "$[2].author" == "not-here-yet"
jsonpath "$[2].event" == "joined"
jsonpath "$[3].author" == "not-here-yet"
jsonpath "$[3].event" == "left"
jsonpath "$[4].author" == "sam/web"
jsonpath "$[4].event" == "joined"
jsonpath "$[5].author" == "sam"
jsonpath "$[5].event" == "manages"
jsonpath "$[6].author" == "karo"
jsonpath "$[6].event" == "manages"
jsonpath "$[7].author" == "sam/web"
jsonpath "$[7].event" == "left"
jsonpath "$[8].author" == "sam"
jsonpath "$[8].event" == "left"
