package encoding_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/xtls/xray-core/common/buf"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/uuid"
	"github.com/xtls/xray-core/proxy/vless"
	"github.com/xtls/xray-core/proxy/vless/encoding"
)

func TestRequestClientID(t *testing.T) {
	id := uuid.New()
	user := &protocol.MemoryUser{Account: toAccount(&vless.Account{Id: id.String()})}
	validator := new(vless.MemoryValidator)
	if err := validator.Add(user); err != nil {
		t.Fatal(err)
	}
	req := &protocol.RequestHeader{
		User: user, Command: protocol.RequestCommandTCP,
		Address: net.DomainAddress("example.com"), Port: 443,
		ClientId: 0x0807060504030201,
	}
	var wire bytes.Buffer
	if err := encoding.EncodeRequestHeader(&wire, req, &encoding.Addons{}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(wire.Bytes()[17:25], []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal("expected little-endian client ID after UUID")
	}
	for _, n := range []int{0, 18, 25, wire.Len()} {
		first := buf.FromBytes(wire.Bytes()[:n])
		reader := io.MultiReader(first, bytes.NewReader(wire.Bytes()[n:]))
		_, got, _, _, err := encoding.DecodeRequestHeader(n != 0, first, reader, validator)
		if err != nil {
			t.Fatalf("first read %d: %v", n, err)
		}
		if got.ClientId != req.ClientId || got.Destination() != req.Destination() {
			t.Fatalf("first read %d: unexpected request %+v", n, got)
		}
	}
}
