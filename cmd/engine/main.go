package main

import (
	"fmt"
	spec "github.com/chucheka/qixapay-processor-engine/internal/iso"
	"github.com/moov-io/iso8583"
	connection "github.com/moov-io/iso8583-connection"
	"github.com/moov-io/iso8583-connection/server"
	"github.com/moov-io/iso8583/network"
	"io"
	"log"
)

func main() {

	addr := ":8762"

	srv := server.New(
		spec.StableCoinSpec,
		readMessageLength,
		writeMessageLength,
		connection.InboundMessageHandler(handleMessage),
		connection.ErrorHandler(func(err error) {
			log.Println("connection error:", err)
		}))

	log.Printf("ISO 8583 server listening on %s", addr)

	err := srv.Start(addr)

	if err != nil {
		fmt.Println(err)
		return
	}
}

func readMessageLength(r io.Reader) (int, error) {
	h := network.NewBinary2BytesHeader()
	_, err := h.ReadFrom(r)
	return h.Length(), err
}

func writeMessageLength(w io.Writer, length int) (int, error) {
	h := network.NewBinary2BytesHeader()
	h.SetLength(length)
	return h.WriteTo(w)
}

func handleMessage(conn *connection.Connection, msg *iso8583.Message) {
	mti, err := msg.GetMTI()
	if err != nil {
		log.Println("bad MTI:", err)
		return
	}

	resp, err := route(msg, mti)
	if err != nil {
		log.Printf("handler error (MTI %s): %v", mti, err)
		return
	}

	if err := conn.Reply(resp); err != nil {
		log.Printf("reply error: %v", err)
	}
}

func route(msg *iso8583.Message, mti string) (*iso8583.Message, error) {
	switch mti {
	case "0100", "0200":
		return handleAuthorization(msg)
	case "0400", "0420":
		return handleReversal(msg)
	case "0800":
		return handleNetworkManagement(msg)
	default:
		return handleAuthorization(msg)
	}
}

func handleAuthorization(req *iso8583.Message) (*iso8583.Message, error) {
	resp := iso8583.NewMessage(spec.StableCoinSpec)

	mti, _ := req.GetMTI()

	resp.MTI(responseMTI(mti))

	// Echo key fields back for correlation
	for _, f := range []int{2, 3, 4, 7, 11, 12, 13, 14, 37, 41, 42, 49} {
		if val, err := req.GetString(f); err == nil {
			_ = resp.Field(f, val)
		}
	}

	// Your approval logic here
	_ = resp.Field(39, "00")     // approved
	_ = resp.Field(38, "AUTH01") // authorization ID

	return resp, nil
}

func handleReversal(req *iso8583.Message) (*iso8583.Message, error) {
	resp := iso8583.NewMessage(spec.StableCoinSpec)

	mti, _ := req.GetMTI()

	resp.MTI(responseMTI(mti))

	for _, f := range []int{11, 37, 90} {
		if val, err := req.GetString(f); err == nil {
			_ = resp.Field(f, val)
		}
	}

	_ = resp.Field(39, "00")
	return resp, nil
}

func handleNetworkManagement(req *iso8583.Message) (*iso8583.Message, error) {
	resp := iso8583.NewMessage(spec.StableCoinSpec)

	resp.MTI("0810")

	for _, f := range []int{11, 70} {
		if val, err := req.GetString(f); err == nil {
			_ = resp.Field(f, val)
		}
	}

	_ = resp.Field(39, "00")
	return resp, nil
}

func responseMTI(mti string) string {
	if len(mti) != 4 {
		return mti
	}
	switch mti[2] {
	case '0':
		return mti[:2] + "1" + mti[3:]
	case '2':
		return mti[:2] + "3" + mti[3:]
	default:
		return mti
	}
}
