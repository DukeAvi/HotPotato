local sequence = 0
function request()
  sequence = sequence + 1
  wrk.headers["X-Hash-Key"] = tostring(sequence % 4096)
  local path = sequence % 10 == 0 and "/payload?delay=200ms" or "/payload"
  return wrk.format("GET", path)
end
