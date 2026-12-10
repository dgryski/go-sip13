package sip13

import "testing"

// Generated with github.com/veorq/SipHash halfsiphash.c, cROUNDS=1 dROUNDS=3.
var wantHalf13 = []uint32{
	0x5814c896,
	0xe7e864ca,
	0xbc4b0e30,
	0x01539939,
	0x7e059ea6,
	0x88e3d89b,
	0xa0080b65,
	0x9d38d9d6,
	0x577999b1,
	0xc839caed,
	0xe4fa32cf,
	0x959246ee,
	0x6b28096c,
	0x66dd9cd6,
	0x16658a7c,
	0xd0257b04,
	0x8b31d501,
	0x2b1cd04b,
	0x06712339,
	0x522aca67,
	0x911bb605,
	0x90a65f0e,
	0xf826ef7b,
	0x62512deb,
	0x57150ad7,
	0x5d473507,
	0x1ec47442,
	0xab64afd3,
	0x0a4100d0,
	0x6d2ce652,
	0x2331b6a3,
	0x08d8791a,
	0xbc6dda8d,
	0xe0f6c934,
	0xb0652033,
	0x9b9851cc,
	0x7c46fb7f,
	0x732ba8cb,
	0xf142997a,
	0xfcc9aa1b,
	0x05327eb2,
	0xe110131c,
	0xf9e5e7c0,
	0xa7d708a6,
	0x11795ab1,
	0x65671619,
	0x9f5fff91,
	0xd89c5267,
	0x007783eb,
	0x95766243,
	0xab639262,
	0x9c7e1390,
	0xc368dda6,
	0x38ddc455,
	0xfa13d379,
	0x979ea4e8,
	0x53ecd77e,
	0x2ee80657,
	0x33dbb66a,
	0xae3f0577,
	0x88b4c4cc,
	0x3e7f480b,
	0x74c1ebf8,
	0x87178304,
}

func TestHalfSip13(t *testing.T) {
	var k0 uint32 = 0x03020100
	var k1 uint32 = 0x07060504

	var p [64]byte
	for i := 0; i < 64; i++ {
		p[i] = byte(i)
		if got := HalfSum32(k0, k1, p[:i]); got != wantHalf13[i] {
			t.Errorf("HalfSum32([%d])=%08x, want %08x", i, got, wantHalf13[i])
		}
		if got := HalfSum32Str(k0, k1, string(p[:i])); got != wantHalf13[i] {
			t.Errorf("HalfSum32Str([%d])=%08x, want %08x", i, got, wantHalf13[i])
		}
	}
}

var sum32 uint32

func BenchmarkHalfSip13(b *testing.B) {
	var pb [64]byte
	for i := range pb {
		pb[i] = byte(i)
	}
	for k := 0; k < b.N; k++ {
		for i := 0; i < 64; i++ {
			sum32 += HalfSum32(0x03020100, 0x07060504, pb[:i])
		}
	}
	b.SetBytes(int64((64 + 65) / 2))
}
