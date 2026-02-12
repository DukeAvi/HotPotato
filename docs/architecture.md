# Request path

The listener builds a list of eligible backends for each request. The scheduler
picks one; its active count stays up until the response finishes. Weighted
rotation uses smooth weights. Two choices samples distinct peers. The hash
ring has 128 points per backend and uses `X-Hash-Key`, falling back to client IP.

One shared transport pools idle connections. The proxy streams bodies and
replaces inbound forwarding headers. A transport error or a 502, 503 or 504
marks a backend down. An idempotent request gets at most one failover within
its original deadline, and only if its body is absent or can be replayed.
Streaming uploads are not buffered. With no eligible peers the proxy sends 503.

Each backend has a separate `/health` probe. A 2xx reply puts it back in the
pool. During `slow_start`, its chance of admission grows linearly with elapsed
time; a lone recovering backend can still serve traffic. A fast health reply
does not measure application latency. SIGTERM stops accepting connections and
gives active handlers the shutdown interval to finish.
