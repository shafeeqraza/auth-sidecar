-- Strip caller-provided identity and proxy control headers before authentication.
local limit = tonumber(os.getenv("JWT_MAX_HEADER_BYTES"))
local function reject(handle, status, code, message, allow)
  local id = handle:headers():get("x-request-id")
  local headers = {[":status"]=tostring(status), ["content-type"]="application/json", ["x-request-id"]=id}
  if status == 401 then headers["www-authenticate"] = "Bearer" end
  if allow then headers["allow"] = allow end
  handle:respond(headers, string.format('{"code":"%s","message":"%s","request_id":"%s"}',code,message,id))
end

function envoy_on_request(handle)
  local headers = handle:headers()
  local remove = {}
  for k,_ in pairs(headers) do
    if k:match("^x%-pmf%-") or k:match("^x%-envoy%-") or k=="x-user-id" or k=="x-caller-id" or k=="x-service-name" then
      remove[#remove+1] = k
    end
  end
  for _,k in ipairs(remove) do headers:remove(k) end
  local id = headers:get("x-request-id")
  if not id or #id > 128 or not id:match("^[%w._%-]+$") or headers:getNumValues("x-request-id") ~= 1 then
    headers:replace("x-request-id",handle:timestampString(EnvoyTimestampResolution.MICROSECOND).."-"..math.random(100000,999999))
  end

  local meta = handle:route():metadata("pmf")
  local mode = meta:get("mode")
  if mode=="missing" then return reject(handle,404,"not_found","Not Found") end
  if mode=="method" then return reject(handle,405,"method_not_allowed","Method Not Allowed",meta:get("allow")) end
  if mode=="public" then
    headers:remove("authorization")
    return
  end
  local auth = headers:get("authorization")
  if not auth or #auth > limit or headers:getNumValues("authorization") ~= 1 or
      not auth:match("^[Bb][Ee][Aa][Rr][Ee][Rr] [%w_%-]+%.[%w_%-]+%.[%w_%-]+$") then
    return reject(handle,401,"unauthorized","Unauthorized")
  end
  headers:replace("authorization","Bearer "..auth:sub(8))
end
