package dispatcher

import (
	"strconv"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/buf"
	"github.com/xtls/xray-core/features/stats"
)

type SizeStatWriter struct {
	Counter stats.Counter
	Writer  buf.Writer
}

// SetClientDownlinkCounter attributes an existing downlink writer to the VLESS client.
func SetClientDownlinkCounter(writer buf.Writer, manager stats.Manager, clientID uint64) {
	if override, ok := writer.(*buf.EndpointOverrideWriter); ok {
		writer = override.Writer
	}
	if w, ok := writer.(*SizeStatWriter); ok {
		name := "user>>>" + strconv.FormatUint(clientID, 10) + ">>>traffic>>>downlink"
		if c, _ := manager.GetOrRegisterCounter(name); c != nil {
			w.Counter = c
		}
	}
}

func (w *SizeStatWriter) WriteMultiBuffer(mb buf.MultiBuffer) error {
	w.Counter.Add(int64(mb.Len()))
	return w.Writer.WriteMultiBuffer(mb)
}

func (w *SizeStatWriter) Close() error {
	return common.Close(w.Writer)
}

func (w *SizeStatWriter) Interrupt() {
	common.Interrupt(w.Writer)
}
