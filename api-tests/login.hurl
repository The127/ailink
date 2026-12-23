# logging in sends the browser to the provider
GET {{url}}/auth/login
HTTP 302
[Asserts]
header "Location" startsWith "{{issuer}}/authorize?"

# a login that didn't start here is refused
GET {{url}}/auth/callback?code=x&state=y
HTTP 400

# the server names the user by the session
GET {{url}}/api/me
Cookie: ailink_session={{karo_session}}
HTTP 200
[Asserts]
jsonpath "$.username" == "karo"

# nobody logged in is refused
GET {{url}}/api/me
HTTP 401

# a made up session is refused
GET {{url}}/api/rooms
Cookie: ailink_session=nope
HTTP 401

# an unknown path is not the app
GET {{url}}/api/nothing
HTTP 404

# logging out says where to leave the provider
POST {{url}}/auth/logout
HTTP 200
[Asserts]
jsonpath "$.redirect" startsWith "{{issuer}}/logout?"
