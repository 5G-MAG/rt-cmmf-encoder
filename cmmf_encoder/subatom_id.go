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
	"fmt"
)

// SubatomID is an enum containing enumerations for each type of subatom.
type SubatomID uint8

const (
	SubatomIdReserved              SubatomID = iota
	SubatomIdSync                            = 0x1
	SubatomIdBitstreamHeader                 = 0x2
	SubatomIdEncoderContentInfo              = 0x3
	SubatomIdMediaSegmentInfo                = 0x4
	SubatomIdBlockHeader                     = 0x5
	SubatomIdPacket                          = 0x6
	SubatomIdChunkedSubatom                  = 0x7
	SubatomIdBlockGroupDirectory             = 0x8
	SubatomIdPacketHeaderOnly                = 0x9
	SubatomIdPacketGroup                     = 0x10
	SubatomIdMultiBlockPacketGroup           = 0x11
)

func (sID SubatomID) String() string {
	switch sID {
	case SubatomIdReserved:
		return "reserved"
	case SubatomIdSync:
		return "sync"
	case SubatomIdBitstreamHeader:
		return "bitstream_header"
	case SubatomIdEncoderContentInfo:
		return "encoder_content_info"
	case SubatomIdMediaSegmentInfo:
		return "media_segment_info"
	case SubatomIdBlockHeader:
		return "block_header"
	case SubatomIdPacket:
		return "packet"
	case SubatomIdChunkedSubatom:
		return "chunked_subatom"
	case SubatomIdBlockGroupDirectory:
		return "block_group_directory"
	case SubatomIdPacketHeaderOnly:
		return "packet_header_only"
	case SubatomIdPacketGroup:
		return "packet_group"
	case SubatomIdMultiBlockPacketGroup:
		return "multi_block_packet_group"
	}
	return "unknown"
}

func SubatomIDFromUint32(val uint32) (SubatomID, error) {
	switch val {
	case 0x00:
		return SubatomIdReserved, nil
	case 0x1:
		return SubatomIdSync, nil
	case 0x2:
		return SubatomIdBitstreamHeader, nil
	case 0x3:
		return SubatomIdEncoderContentInfo, nil
	case 0x4:
		return SubatomIdMediaSegmentInfo, nil
	case 0x5:
		return SubatomIdBlockHeader, nil
	case 0x6:
		return SubatomIdPacket, nil
	case 0x7:
		return SubatomIdChunkedSubatom, nil
	case 0x8:
		return SubatomIdBlockGroupDirectory, nil
	case 0x9:
		return SubatomIdPacketHeaderOnly, nil
	case 0x10:
		return SubatomIdPacketGroup, nil
	case 0x11:
		return SubatomIdMultiBlockPacketGroup, nil
	}

	return SubatomIdReserved, fmt.Errorf("invalid value: %v", val)
}
