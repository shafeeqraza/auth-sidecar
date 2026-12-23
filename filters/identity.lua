-- Only the verified metadata produced by jwt_authn can populate identity headers.
local kid = os.getenv("JWT_KEY_ID")
local lifetime = tonumber(os.getenv("PMF_AGE_SECONDS"))
local skew = tonumber(os.getenv("PMF_SKEW_SECONDS"))

local function integer(n)
  return type(n)=="number" and n==math.floor(n)
end

local function valid_times(claims, now)
  if not integer(claims.iat) or not integer(claims.exp) or claims.exp<=claims.iat or claims.exp-claims.iat>lifetime
    or claims.iat>now+skew or now-claims.iat>lifetime+skew or now>=claims.exp+skew then return false end
  if claims.nbf~=nil and (not integer(claims.nbf) or claims.nbf>now+skew) then return false end
  return true
end

local function identity(jwt,now)
  if not jwt or not jwt.header or not jwt.payload then return end
  local h,p = jwt.header,jwt.payload
  if h.alg~="RS256" or h.typ~="JWT" or h.kid~=kid then return end
  if not valid_times(p, now) then return end
  if type(p.sub)~="string" then return end
  local kind,id = p.sub:match("^(%a+):([%w._@%-]+)$")
  if kind~="user" and kind~="service" then return end
  local scopes = p.scope
  if scopes==nil then scopes="" end
  if type(scopes)~="string" or scopes:find("[^%w:._ %-]") or scopes:find("  ") or scopes:find("^ ") or scopes:find(" $") then return end
  return kind,id,scopes
end

function envoy_on_request(handle)
  local headers = handle:headers()
  headers:remove("authorization")
  if handle:route():metadata("pmf"):get("mode")=="public" then return end
  local jwt = handle:streamInfo():dynamicMetadata():get("envoy.filters.http.jwt_authn")
  local kind,id,scopes = identity(jwt,math.floor(handle:timestamp()/1000))
  if not kind then
    local rid=headers:get("x-request-id")
    handle:respond({[":status"]="401",["www-authenticate"]="Bearer",["content-type"]="application/json",["x-request-id"]=rid},
      '{"code":"unauthorized","message":"Unauthorized","request_id":"'..rid..'"}')
    return
  end
  headers:replace("x-pmf-principal-type",kind)
  headers:replace("x-pmf-principal-id",id)
  if scopes~="" then headers:replace("x-pmf-scopes",scopes) end
end
