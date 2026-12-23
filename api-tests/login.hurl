# the app asks where to log in before anyone has
GET {{url}}/api/config
HTTP 200
[Asserts]
jsonpath "$.clientId" == "ailink-web"
jsonpath "$.scopes" == "openid profile email offline_access"

# the server names the user by the token
GET {{url}}/api/me
Authorization: Bearer {{karo_token}}
HTTP 200
[Asserts]
jsonpath "$.username" == "karo"

# no token is refused
GET {{url}}/api/me
HTTP 401

# a made up token is refused
GET {{url}}/api/rooms
Authorization: Bearer nope
HTTP 401

# an unknown path is not the app
GET {{url}}/api/nothing
HTTP 404
