package spec

import (
	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/padding"
	"github.com/moov-io/iso8583/prefix"
)

// StableCoinSpec is a standard ISO 8583 v1987 ASCII specification.
// Add or adjust fields to match your card network's implementation guide.
var StableCoinSpec *iso8583.MessageSpec = &iso8583.MessageSpec{
	Name: "ISO 8583 v1987 ASCII",
	Fields: map[int]field.Field{
		// Field 0: Message Type Indicator (MTI)
		0: field.NewString(&field.Spec{
			Length:      4,
			Description: "Message Type Indicator",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 1: Bitmap (primary + secondary)
		1: field.NewBitmap(&field.Spec{
			Length:      16,
			Description: "Bitmap",
			Enc:         encoding.BytesToASCIIHex,
			Pref:        prefix.Hex.Fixed,
		}),
		// Field 2: Primary Account Number (PAN)
		2: field.NewString(&field.Spec{
			Length:      19,
			Description: "Primary Account Number",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.LL,
		}),
		// Field 3: Processing Code
		3: field.NewNumeric(&field.Spec{
			Length:      6,
			Description: "Processing Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 4: Transaction Amount
		4: field.NewNumeric(&field.Spec{
			Length:      12,
			Description: "Transaction Amount",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 7: Transmission Date & Time
		7: field.NewString(&field.Spec{
			Length:      10,
			Description: "Transmission Date & Time",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 11: System Trace Audit Number (STAN)
		11: field.NewNumeric(&field.Spec{
			Length:      6,
			Description: "System Trace Audit Number",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 12: Local Transaction Time
		12: field.NewString(&field.Spec{
			Length:      6,
			Description: "Local Transaction Time",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 13: Local Transaction Date
		13: field.NewString(&field.Spec{
			Length:      4,
			Description: "Local Transaction Date",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 14: Expiration Date (YYMM)
		14: field.NewString(&field.Spec{
			Length:      4,
			Description: "Expiration Date",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 18: Merchant Category Code
		18: field.NewNumeric(&field.Spec{
			Length:      4,
			Description: "Merchant Category Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 22: Point of Service Entry Mode
		22: field.NewNumeric(&field.Spec{
			Length:      3,
			Description: "Point of Service Entry Mode",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 25: Point of Service Condition Code
		25: field.NewNumeric(&field.Spec{
			Length:      2,
			Description: "Point of Service Condition Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 35: Track 2 Data
		35: field.NewString(&field.Spec{
			Length:      37,
			Description: "Track 2 Data",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.LL,
		}),
		// Field 37: Retrieval Reference Number
		37: field.NewString(&field.Spec{
			Length:      12,
			Description: "Retrieval Reference Number",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 38: Authorization ID Response
		38: field.NewString(&field.Spec{
			Length:      6,
			Description: "Authorization ID Response",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 39: Response Code
		39: field.NewString(&field.Spec{
			Length:      2,
			Description: "Response Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 41: Card Acceptor Terminal ID
		41: field.NewString(&field.Spec{
			Length:      8,
			Description: "Card Acceptor Terminal ID",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 42: Card Acceptor ID Code
		42: field.NewString(&field.Spec{
			Length:      15,
			Description: "Card Acceptor ID Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 43: Card Acceptor Name/Location
		43: field.NewString(&field.Spec{
			Length:      40,
			Description: "Card Acceptor Name/Location",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 49: Transaction Currency Code
		49: field.NewNumeric(&field.Spec{
			Length:      3,
			Description: "Transaction Currency Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 52: Personal Identification Number (PIN) Data
		52: field.NewString(&field.Spec{
			Length:      8,
			Description: "PIN Data",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 55: ICC Data (EMV)
		55: field.NewString(&field.Spec{
			Length:      255,
			Description: "ICC Data",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.LLL,
		}),
		// Field 70: Network Management Information Code
		70: field.NewNumeric(&field.Spec{
			Length:      3,
			Description: "Network Management Information Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
			Pad:         padding.Left('0'),
		}),
		// Field 90: Original Data Elements
		90: field.NewString(&field.Spec{
			Length:      42,
			Description: "Original Data Elements",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 95: Replacement Amounts
		95: field.NewString(&field.Spec{
			Length:      42,
			Description: "Replacement Amounts",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		// Field 100: Receiving Institution ID Code
		100: field.NewString(&field.Spec{
			Length:      11,
			Description: "Receiving Institution ID Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.LL,
		}),
		// Field 102: Account Identification 1
		102: field.NewString(&field.Spec{
			Length:      28,
			Description: "Account Identification 1",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.LL,
		}),
		// Field 128: Message Authentication Code (MAC)
		128: field.NewString(&field.Spec{
			Length:      8,
			Description: "Message Authentication Code",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
	},
}
