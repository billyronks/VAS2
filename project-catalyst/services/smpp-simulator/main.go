package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"sync/atomic"
	"time"
)

// SMPP Simulator - Acts as an SMSC for testing
// Accepts binds, receives SubmitSM, sends DeliverSM (DLRs)

var (
	systemID = "smppsim"
	password = "password"
	port     = ":2776"
	messageCounter atomic.Int64
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting smpp-simulator", "port", port, "system_id", systemID)

	listener, err := net.Listen("tcp", port)
	if err != nil {
		logger.Error("failed to start listener", "error", err)
		os.Exit(1)
	}
	defer listener.Close()

	logger.Info("smpp simulator listening", "addr", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			logger.Error("accept error", "error", err)
			continue
		}
		go handleConnection(logger, conn)
	}
}

func handleConnection(logger *slog.Logger, conn net.Conn) {
	logger.Info("new connection", "remote", conn.RemoteAddr())
	defer conn.Close()

	// Simple SMPP server implementation
	buf := make([]byte, 4096)
	
	for {
		n, err := conn.Read(buf)
		if err != nil {
			logger.Info("connection closed", "remote", conn.RemoteAddr())
			return
		}

		if n < 16 {
			continue
		}

		// Parse PDU header
		cmdID := uint32(buf[4])<<24 | uint32(buf[5])<<16 | uint32(buf[6])<<8 | uint32(buf[7])
		seqNum := uint32(buf[12])<<24 | uint32(buf[13])<<16 | uint32(buf[14])<<8 | uint32(buf[15])

		switch cmdID {
		case 0x00000009: // bind_transceiver
			logger.Info("received bind_transceiver", "seq", seqNum)
			resp := buildBindResponse(seqNum, systemID)
			conn.Write(resp)
			logger.Info("sent bind_transceiver_resp", "seq", seqNum)

		case 0x00000004: // submit_sm
			msgID := messageCounter.Add(1)
			logger.Info("received submit_sm", "seq", seqNum, "msg_id", msgID)
			
			// Send SubmitSM response
			resp := buildSubmitSMResponse(seqNum, fmt.Sprintf("%d", msgID))
			conn.Write(resp)
			logger.Info("sent submit_sm_resp", "seq", seqNum, "msg_id", msgID)

			// Send DLR after delay (simulating delivery)
			go func(id int64, seq uint32) {
				time.Sleep(2 * time.Second)
				dlr := buildDeliverSM(id)
				conn.Write(dlr)
				logger.Info("sent deliver_sm (DLR)", "msg_id", id, "status", "DELIVRD")
			}(msgID, seqNum)

		case 0x00000015: // enquire_link
			logger.Debug("received enquire_link", "seq", seqNum)
			resp := buildEnquireLinkResponse(seqNum)
			conn.Write(resp)

		case 0x00000006: // unbind
			logger.Info("received unbind", "seq", seqNum)
			resp := buildUnbindResponse(seqNum)
			conn.Write(resp)
			return

		default:
			logger.Warn("unknown command", "cmd_id", fmt.Sprintf("0x%08x", cmdID))
		}
	}
}

// PDU builders

func buildBindResponse(seqNum uint32, sysID string) []byte {
	// bind_transceiver_resp
	sysIDBytes := []byte(sysID)
	bodyLen := len(sysIDBytes) + 1
	totalLen := 16 + bodyLen

	pdu := make([]byte, totalLen)
	// Header
	pdu[0] = byte(totalLen >> 24)
	pdu[1] = byte(totalLen >> 16)
	pdu[2] = byte(totalLen >> 8)
	pdu[3] = byte(totalLen)
	// Command ID: bind_transceiver_resp (0x80000009)
	pdu[4] = 0x80
	pdu[5] = 0x00
	pdu[6] = 0x00
	pdu[7] = 0x09
	// Status: OK (0)
	pdu[8] = 0x00
	pdu[9] = 0x00
	pdu[10] = 0x00
	pdu[11] = 0x00
	// Sequence number
	pdu[12] = byte(seqNum >> 24)
	pdu[13] = byte(seqNum >> 16)
	pdu[14] = byte(seqNum >> 8)
	pdu[15] = byte(seqNum)
	// Body: system_id
	copy(pdu[16:], sysIDBytes)
	pdu[16+len(sysIDBytes)] = 0x00

	return pdu
}

func buildSubmitSMResponse(seqNum uint32, msgID string) []byte {
	msgIDBytes := []byte(msgID)
	bodyLen := len(msgIDBytes) + 1
	totalLen := 16 + bodyLen

	pdu := make([]byte, totalLen)
	// Header
	pdu[0] = byte(totalLen >> 24)
	pdu[1] = byte(totalLen >> 16)
	pdu[2] = byte(totalLen >> 8)
	pdu[3] = byte(totalLen)
	// Command ID: submit_sm_resp (0x80000004)
	pdu[4] = 0x80
	pdu[5] = 0x00
	pdu[6] = 0x00
	pdu[7] = 0x04
	// Status: OK
	pdu[8] = 0x00
	pdu[9] = 0x00
	pdu[10] = 0x00
	pdu[11] = 0x00
	// Sequence number
	pdu[12] = byte(seqNum >> 24)
	pdu[13] = byte(seqNum >> 16)
	pdu[14] = byte(seqNum >> 8)
	pdu[15] = byte(seqNum)
	// Body: message_id
	copy(pdu[16:], msgIDBytes)

	return pdu
}

func buildDeliverSM(msgID int64) []byte {
	// Build DLR message
	dlrText := fmt.Sprintf("id:%d sub:001 dlvrd:001 submit date:2401161100 done date:2401161101 stat:DELIVRD err:000 text:", msgID)
	
	// Simplified DeliverSM PDU
	srcAddr := []byte("MNO\x00")
	dstAddr := []byte("234801234\x00")
	shortMsg := []byte(dlrText)

	bodyLen := len(srcAddr) + len(dstAddr) + len(shortMsg) + 20 // extra fields
	totalLen := 16 + bodyLen

	pdu := make([]byte, totalLen)
	// Header
	pdu[0] = byte(totalLen >> 24)
	pdu[1] = byte(totalLen >> 16)
	pdu[2] = byte(totalLen >> 8)
	pdu[3] = byte(totalLen)
	// Command ID: deliver_sm (0x00000005)
	pdu[4] = 0x00
	pdu[5] = 0x00
	pdu[6] = 0x00
	pdu[7] = 0x05
	// Status
	pdu[8] = 0x00
	pdu[9] = 0x00
	pdu[10] = 0x00
	pdu[11] = 0x00
	// Sequence
	pdu[12] = 0x00
	pdu[13] = 0x00
	pdu[14] = 0x00
	pdu[15] = byte(msgID & 0xFF)

	// Body (simplified)
	offset := 16
	pdu[offset] = 0x00 // service_type null
	offset++
	pdu[offset] = 0x01 // source_addr_ton
	offset++
	pdu[offset] = 0x01 // source_addr_npi
	offset++
	copy(pdu[offset:], srcAddr)
	offset += len(srcAddr)
	pdu[offset] = 0x01 // dest_addr_ton
	offset++
	pdu[offset] = 0x01 // dest_addr_npi
	offset++
	copy(pdu[offset:], dstAddr)
	offset += len(dstAddr)
	pdu[offset] = 0x04 // esm_class (DLR)
	offset++
	pdu[offset] = 0x00 // protocol_id
	offset++
	pdu[offset] = 0x00 // priority_flag
	offset++
	pdu[offset] = 0x00 // schedule_delivery_time null
	offset++
	pdu[offset] = 0x00 // validity_period null
	offset++
	pdu[offset] = 0x00 // registered_delivery
	offset++
	pdu[offset] = 0x00 // replace_if_present_flag
	offset++
	pdu[offset] = 0x00 // data_coding
	offset++
	pdu[offset] = 0x00 // sm_default_msg_id
	offset++
	pdu[offset] = byte(len(shortMsg)) // sm_length
	offset++
	copy(pdu[offset:], shortMsg)

	return pdu
}

func buildEnquireLinkResponse(seqNum uint32) []byte {
	pdu := make([]byte, 16)
	// Length
	pdu[0] = 0x00
	pdu[1] = 0x00
	pdu[2] = 0x00
	pdu[3] = 0x10
	// Command ID: enquire_link_resp (0x80000015)
	pdu[4] = 0x80
	pdu[5] = 0x00
	pdu[6] = 0x00
	pdu[7] = 0x15
	// Status
	pdu[8] = 0x00
	pdu[9] = 0x00
	pdu[10] = 0x00
	pdu[11] = 0x00
	// Sequence
	pdu[12] = byte(seqNum >> 24)
	pdu[13] = byte(seqNum >> 16)
	pdu[14] = byte(seqNum >> 8)
	pdu[15] = byte(seqNum)
	return pdu
}

func buildUnbindResponse(seqNum uint32) []byte {
	pdu := make([]byte, 16)
	pdu[0] = 0x00
	pdu[1] = 0x00
	pdu[2] = 0x00
	pdu[3] = 0x10
	// Command ID: unbind_resp (0x80000006)
	pdu[4] = 0x80
	pdu[5] = 0x00
	pdu[6] = 0x00
	pdu[7] = 0x06
	pdu[8] = 0x00
	pdu[9] = 0x00
	pdu[10] = 0x00
	pdu[11] = 0x00
	pdu[12] = byte(seqNum >> 24)
	pdu[13] = byte(seqNum >> 16)
	pdu[14] = byte(seqNum >> 8)
	pdu[15] = byte(seqNum)
	return pdu
}
