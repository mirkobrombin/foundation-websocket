# websocket

The server side of WebSocket (RFC 6455) for Foundation programs. The package moves no bytes, so
it works over any connection the program already holds.

- `HeadSize` tells when the head of an HTTP request has arrived. `ReadRequest` reads its method,
  path, Origin and, for an upgrade, Sec-WebSocket-Key.
- `Accepting` writes the 101 response for a key.
- `NewReader` reads client frames. It requires the mask, joins fragments, answers control
  frames between them as separate messages and refuses anything over its limit.
- `Frame` and `CloseFrame` write server frames.

## Use

```
dependency websocket ^0.1.0 registry foundation
```

```foundation
import websocket
import std.bytes

fn greet(head String) Result<String, String> {
    const request = websocket.ReadRequest(head) else reason {
        return .Err(reason)
    }
    websocket.Accepting(request.Key)
}
```

The tests check against gobwas/ws. `gen/` writes a client handshake and masked frames with
`go run . > ../testdata/vectors.txt`. With `WEBSOCKET_REPORT` set, the tests write server
frames, which `go run . check < report` reads back.

## License

MIT OR Apache-2.0.
