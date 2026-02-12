wrk.method = "GET"
wrk.path = "/payload"
wrk.headers["Accept"] = "application/octet-stream"

local sequence = 0
function request()
  sequence = sequence + 1
  wrk.headers["X-Hash-Key"] = tostring(sequence % 4096)
  return wrk.format()
end
