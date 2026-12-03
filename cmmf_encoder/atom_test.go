/******************************************************************************
 * 5G-MAG Reference Tools: CMMF Encoder
 ******************************************************************************
 * Copyright: (C)2024-2026 Dolby Laboratories Inc.
 * License: 5G-MAG Public License v1
 *
 * Licensed under the License terms and conditions for use, reproduction, and
 * distribution of 5G-MAG software (the “License”).  You may not use this file
 * except in compliance with the License.  You may obtain a copy of the License at
 * https://www.5g-mag.com/reference-tools.  Unless required by applicable law or
 * agreed to in writing, software distributed under the License is distributed on
 * an “AS IS” BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express
 * or implied.
 *
 * See the License for the specific language governing permissions and limitations
 * under the License.
 */

package cmmf_encoder

import (
	"math"
	"reflect"
	"testing"
)

func Test_writeSubatomHeader_AtomTypes(t *testing.T) {
	tests := []struct {
		name        string
		buffer      []byte
		subatomType SubatomID
		subatomSize uint32
		want        []byte
	}{
		// The 'want' values were worked out by hand using the bitstream.
		{
			name:        "Sync atom",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdSync,
			subatomSize: 1,
			want:        []byte{0x10, 0x01},
		},
		{
			name:        "Bitstream header",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdBitstreamHeader,
			subatomSize: 10,
			want:        []byte{0x20, 0x0a},
		},
		{
			name:        "Encoder content info",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdEncoderContentInfo,
			subatomSize: 30,
			want:        []byte{0x30, 0x1e},
		},
		{
			name:        "Media Segment Info",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdMediaSegmentInfo,
			subatomSize: 25,
			want:        []byte{0x40, 0x19},
		},
		{
			name:        "Block header",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdBlockHeader,
			subatomSize: 15,
			want:        []byte{0x50, 0x0f},
		},
		{
			name:        "Packet",
			buffer:      make([]byte, 3),
			subatomType: SubatomIdPacket,
			subatomSize: 42000,
			want:        []byte{0x61, 0xa4, 0x10},
		},
		{
			name:        "Chunked subatom",
			buffer:      make([]byte, 5),
			subatomType: SubatomIdChunkedSubatom,
			subatomSize: 1<<32 - 1,
			want:        []byte{0x73, 0xFF, 0xFF, 0xFF, 0xFF},
		},
		{
			name:        "Block directory",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdBlockGroupDirectory,
			subatomSize: 40,
			want:        []byte{0x80, 0x28},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := writeSubatomHeader(tt.buffer, tt.subatomType, tt.subatomSize)
			if n != len(tt.want) {
				t.Errorf("wrote fewer bytes (%d) than expected (%d)", n, len(tt.want))
			} else if !reflect.DeepEqual(tt.buffer, tt.want) {
				t.Errorf("writeSubatomHeader() = %v, want %v", tt.buffer, tt.want)
			}
		})
	}
}

func Test_writeSubatomHeader_AtomSizes(t *testing.T) {
	tests := []struct {
		name        string
		buffer      []byte
		subatomType SubatomID
		subatomSize uint32
		want        []byte
	}{
		{
			name:        "Size 0",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdPacket,
			subatomSize: 0,
			want:        []byte{0x60, 0x00},
		},
		{
			name:        "Max uint8",
			buffer:      make([]byte, 2),
			subatomType: SubatomIdPacket,
			subatomSize: 255,
			want:        []byte{0x60, 0xFF},
		},
		{
			name:        "Just over uint8",
			buffer:      make([]byte, 3),
			subatomType: SubatomIdPacket,
			subatomSize: 256,
			want:        []byte{0x61, 0x01, 0x00},
		},
		{
			name:        "Max uint16",
			buffer:      make([]byte, 3),
			subatomType: SubatomIdPacket,
			subatomSize: 1<<16 - 1,
			want:        []byte{0x61, 0xFF, 0xFF},
		},
		{
			name:        "Just over uint16",
			buffer:      make([]byte, 4),
			subatomType: SubatomIdPacket,
			subatomSize: 1 << 16,
			want:        []byte{0x62, 0x01, 0x00, 0x00},
		},
		{
			name:        "Max uint24",
			buffer:      make([]byte, 4),
			subatomType: SubatomIdPacket,
			subatomSize: 1<<24 - 1,
			want:        []byte{0x62, 0xFF, 0xFF, 0xFF},
		},
		{
			name:        "Just over uint24",
			buffer:      make([]byte, 5),
			subatomType: SubatomIdPacket,
			subatomSize: 1 << 24,
			want:        []byte{0x63, 0x01, 0x00, 0x00, 0x00},
		},
		{
			name:        "Max uint32",
			buffer:      make([]byte, 5),
			subatomType: SubatomIdPacket,
			subatomSize: 1<<32 - 1,
			want:        []byte{0x63, 0xFF, 0xFF, 0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := writeSubatomHeader(tt.buffer, tt.subatomType, tt.subatomSize)
			if n != len(tt.want) {
				t.Errorf("wrote fewer bytes (%d) than expected (%d)", n, len(tt.want))
			} else if !reflect.DeepEqual(tt.buffer, tt.want) {
				t.Errorf("writeSubatomHeader() = %v, want %v", tt.buffer, tt.want)
			}
		})
	}
}

func Test_writeSubatomHeader_bufferTooBig(t *testing.T) {
	buffer := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}

	writeSubatomHeader(buffer, SubatomIdPacket, math.MaxUint32)
	want := []byte{0x63, 0xFF, 0xFF, 0xFF, 0xFF, 0x06, 0x07, 0x08}

	if !reflect.DeepEqual(buffer, want) {
		t.Errorf("writeSubatomHeader() with too big buffer: got = %v, want %v", buffer, want)
	}
}

func Test_writeSubatomHeader_PanicIfBufferTooSmall(t *testing.T) {
	defer func() {
		if panicVal := recover(); panicVal == nil {
			t.Errorf("writeSubatomHeader() did not panic when expected")
		}
	}()

	// Try to write 2 bytes to a 1 byte buffer
	writeSubatomHeader(make([]byte, 1), SubatomIdSync, 5)
}

func Test_calculateBytesRequiredToStoreNum(t *testing.T) {
	tests := []struct {
		name   string
		number uint32
		want   int
	}{
		{"0", 0, 1},
		{"max uint8", 1<<8 - 1, 1},
		{"just over uint8", 1 << 8, 2},
		{"max uint16", 1<<16 - 1, 2},
		{"just over uint16", 1 << 16, 3},
		{"max uint24", 1<<24 - 1, 3},
		{"just over uint24", 1 << 24, 4},
		{"max uint32", 1<<32 - 1, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calculateBytesRequiredToStoreNum(tt.number); got != tt.want {
				t.Errorf("calculateBytesRequiredToStoreNum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_calculateSubatomHeaderSize(t *testing.T) {
	tests := []struct {
		name        string
		subatomSize uint32
		want        int
	}{
		{"0", 0, 2},
		{"max uint8", 1<<8 - 1, 2},
		{"just over uint8", 1 << 8, 3},
		{"max uint16", 1<<16 - 1, 3},
		{"just over uint16", 1 << 16, 4},
		{"max uint24", 1<<24 - 1, 4},
		{"just over uint24", 1 << 24, 5},
		{"max uint32", 1<<32 - 1, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calculateSubatomHeaderSize(tt.subatomSize); got != tt.want {
				t.Errorf("calculateSubatomHeaderSize() = %v, want %v", got, tt.want)
			}
		})
	}
}
