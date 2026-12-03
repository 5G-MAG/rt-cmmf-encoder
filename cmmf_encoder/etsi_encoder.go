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
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"strings"
)

// ErrNoContent is returned by NewETSIEncoder when the source reader is empty.
//
// This is only a variable because Go will not allow it to be a constant.
// DO NOT MODIFY.
var ErrNoContent = errors.New("no content was provided")

// EncodingParameters contains information about the way in which a block will
// be encoded by the encoder.
type EncodingParameters struct {
	// PacketSize is the number of bytes in each encoded packet, including headers.
	PacketSize int

	// BlockNumSymbols is the number of source symbols into which the source block was
	// split. It also represents the minimum number of packets a decoder needs
	// to receive to decode.
	BlockNumSymbols byte

	// BlockSize is the number of bytes in the source block.
	BlockSize uint32

	// SymbolSize is the number of bytes in each source symbol into which we
	// split the block.
	SymbolSize uint32

	// PaddingSize is the number of bytes of padding we add to the source block
	// so that it would be evenly divisible by `blockNumSymbols`.
	PaddingSize uint32
}

// ETSIEncoder reads the encoder configuration from a "CMMF Encoder configuration" file, reads all the data from the
// source block, and then encodes CMMF packets.
// Refer to section E of the ETSI Technical specification document
// (see https://www.etsi.org/deliver/etsi_ts/103900_103999/103973/01.02.01_60/ts_103973v010201p.pdf)
type ETSIEncoder struct {
	// packetSize is the number of bytes in each encoded packet, including headers.
	packetSize int

	// blockNumSymbols is the number of source symbols into which we split the source block.
	// It also represents the minimum number of packets a decoder needs to
	// receive to decode.
	blockNumSymbols byte

	// paddingSize specifies the number of bytes of padding we add to source
	// block so that it is evenly divisible by blockNumSymbols.
	paddingSize uint32

	// The number of bytes in each source symbol into which we split the block.
	symbolSize uint32

	// sourceBlock is the original data (block) that is to be encoded.
	sourceBlock []byte

	// sourceSymbols store the original block in its packetised form. It
	// provides simple access a required source symbol.
	sourceSymbols [][]byte

	// coeffLookupByVariantID is a mapping from a variant ID to a map of coefficient
	// vectors keyed by the source symbol count
	coeffLookupByVariantID map[string]map[uint8][][]byte

	etsiConfig *ETSIConfig
}

// getPacketIDsFromBitString returns a list of packet indices from a bit-string
func getPacketIDsFromBitString(bitString string) []byte {
	bstr := strings.ReplaceAll(bitString, "b", "")
	pktIds := make([]byte, 0)

	for i := range bstr {
		if bstr[i] == '1' {
			pktIds = append(pktIds, byte(i))
		}
	}

	return pktIds
}

// makeCoefficientLUTPerVariantID creates a lookup table of variantID to a map of coefficient vectors looked up by numSymbols
func (enc *ETSIEncoder) makeCoefficientLUTPerVariantID() {
	for _, info := range enc.etsiConfig.XCDInfo.CoefficientInfo.CoefficientVectorMaps {
		fieldSizeExp := *info.FieldSizeExp
		if fieldSizeExp != 1 {
			slog.Info("encountered unsupported fieldSizeExp (only a value of 1 is currently supported)", "actual", fieldSizeExp)
			continue
		}

		variantID := *info.VariantID
		if _, ok := enc.coeffLookupByVariantID[variantID]; !ok {
			enc.coeffLookupByVariantID[variantID] = make(map[uint8][][]byte)
		}

		numSymbols := uint8(*info.NumSymbols)
		if _, ok := enc.coeffLookupByVariantID[variantID][numSymbols]; !ok {
			listOfPktIDs := make([][]byte, 0)
			for _, coeffVector := range info.CoefficientVectors {
				pktIds := getPacketIDsFromBitString(coeffVector)
				listOfPktIDs = append(listOfPktIDs, pktIds)
			}
			enc.coeffLookupByVariantID[variantID][numSymbols] = listOfPktIDs
		}
	}
}

// EncodeVariant writes a full 'org.etsi.cmmf.a' profile CMMF bitstream to `w`.
//
// The bitstream will contain all encoded packets described in the  `coefficientVectorMap` given by `variantId`.
func (enc *ETSIEncoder) EncodeVariant(variantID string, w io.Writer) error {
	coeffs, ok := enc.coeffLookupByVariantID[variantID][enc.blockNumSymbols]
	if !ok {
		return fmt.Errorf("no coefficient for variant %s", variantID)
	}

	if len(coeffs) != len(enc.sourceSymbols) {
		return fmt.Errorf("mismatch in number of coefficient symbols")
	}

	written := 0
	// first, write the preamble - which consists of the Sync subatom, the Bitstream Header, and the Block Header
	syncSubatom := NewSyncFromEncoderConfig(enc.etsiConfig)
	n, err := w.Write(syncSubatom.Serialize())
	if err != nil {
		return fmt.Errorf("error writing Sync subatom: %w", err)
	}
	written += n

	bitstreamHeader := NewBitstreamHeaderFromEncoderConfig(enc.etsiConfig, uint64(len(enc.sourceBlock)))
	n, err = w.Write(bitstreamHeader.Serialize())
	if err != nil {
		return fmt.Errorf("error writing Bitstream header: %w", err)
	}
	written += n

	blockHeader := NewBlockHeaderFromEncoderConfig(enc.etsiConfig, enc.blockNumSymbols, uint32(len(enc.sourceBlock)), enc.symbolSize)
	n, err = w.Write(blockHeader.Serialize())
	if err != nil {
		return fmt.Errorf("error writing Block header: %w", err)
	}
	slog.Debug("wrote block header bytes", "length", n)

	// now, encode the packets
	for i, c := range coeffs {
		slog.Debug("encoding packet", "id", i)
		encoded, err := enc.Encode(c...)
		if err != nil {
			return fmt.Errorf("error encoding packet: %d: %w", i, err)
		}
		n, err = w.Write(encoded)
		if err != nil {
			return fmt.Errorf("error writing encoded packet %d: %w", i, err)
		}
		slog.Debug("wrote encoded packet bytes", "id", i, "size", n)
	}

	return nil
}

// Encode creates a CMMF Packet that contains the encoding of the given `sourceSymbols`.
//
// Each argument is the index of a source symbol in the source block.
//
// This function will panic if you give it a symbol that is out of range.
func (enc *ETSIEncoder) Encode(sourceSymbols ...byte) ([]byte, error) {
	packet := NewPacketFromEncoderConfig(enc.packetSize, enc.etsiConfig)

	err := enc.encodeInPlace(packet, sourceSymbols...)
	if err != nil {
		return nil, err
	}

	return packet.Data, nil
}

func (enc *ETSIEncoder) encodeInPlace(packet *Packet, sourceSymbols ...byte) error {
	if len(packet.Data) != enc.packetSize {
		return fmt.Errorf("packet is not the correct size (%d): expected %d", len(packet.Data), enc.packetSize)
	}

	codedSymbolStartByte, coeffVecStartBit, err := packet.writePacketHeader(enc.blockNumSymbols, enc.symbolSize)
	if err != nil {
		return err
	}

	for _, symbol := range sourceSymbols {
		if int(symbol) >= len(enc.sourceSymbols) {
			return fmt.Errorf("source symbol index out of bounds: %d", symbol)
		}
		data := enc.sourceSymbols[symbol]
		err := packet.addSourceSymbol(codedSymbolStartByte, coeffVecStartBit, symbol, data)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetEncodingParameters returns key encoding configuration values that this
// encoder will use to encode the block.
func (enc *ETSIEncoder) GetEncodingParameters() EncodingParameters {
	return EncodingParameters{
		PacketSize:      enc.packetSize,
		BlockNumSymbols: enc.blockNumSymbols,
		BlockSize:       uint32(len(enc.sourceBlock)),
		SymbolSize:      enc.symbolSize,
		PaddingSize:     enc.paddingSize,
	}
}

func (enc *ETSIEncoder) GetParsedETSIConfig() *ETSIConfig {
	return enc.etsiConfig
}

// _newBasicEncoderReadSource reads data from `source` into `enc.sourceBlock`.
//
// It is intended to only be used by a BasicEncoder constructor - do not use
// on a fully initialised encoder.
func (enc *ETSIEncoder) _newBasicEncoderReadSource(source io.Reader) error {
	data, err := io.ReadAll(source)
	if err != nil {
		return fmt.Errorf("failed to read all data from source reader: %w", err)
	} else if len(data) == 0 {
		return ErrNoContent
	}
	enc.sourceBlock = data

	return nil
}

// _newBasicEncoderAssignSourceSymbols instantiates `enc`'s `sourceSymbol` slice
// based on the contents of `enc.sourceBlock`.
//
// It is intended to only be used by a BasicEncoder constructor - do not use
// on a fully initialised encoder.
func (enc *ETSIEncoder) _newBasicEncoderAssignSourceSymbols() error {
	if len(enc.sourceBlock) == 0 {
		return fmt.Errorf("source block is uninitialised or empty")
	}
	if enc.blockNumSymbols == 0 || enc.symbolSize == 0 {
		return fmt.Errorf("encoding parameters are uninitialised")
	}
	enc.sourceSymbols = make([][]byte, enc.blockNumSymbols)

	// hook up the pointers to the source symbols.
	for i := 0; i < len(enc.sourceSymbols); i++ {
		start := i * int(enc.symbolSize)
		end := (i + 1) * int(enc.symbolSize)
		if end > len(enc.sourceBlock) {
			end = len(enc.sourceBlock)
		}
		enc.sourceSymbols[i] = enc.sourceBlock[start:end]
	}

	return nil
}

// NewETSIEncoder creates an ETSIEncoder
func NewETSIEncoder(sourceBytesReader, encoderConfigReader io.Reader) (*ETSIEncoder, error) {
	encoder := &ETSIEncoder{}

	etsiEncoderConfig, err := NewValidatedETSIConfig(encoderConfigReader)
	if err != nil {
		return nil, fmt.Errorf("error parsing the ETSI encoder config file: %w", err)
	}
	encoder.etsiConfig = etsiEncoderConfig

	if err := encoder._newBasicEncoderReadSource(sourceBytesReader); err != nil {
		return nil, err
	}

	encParams, err := CalculateEncodingParameters(len(encoder.sourceBlock), encoder.etsiConfig)
	if err != nil {
		return nil, fmt.Errorf("error calculating encoding parameters: %w", err)
	}
	encoder.packetSize = encParams.PacketSize
	encoder.blockNumSymbols = encParams.BlockNumSymbols
	encoder.paddingSize = encParams.PaddingSize
	encoder.symbolSize = encParams.SymbolSize

	if err := encoder._newBasicEncoderAssignSourceSymbols(); err != nil {
		return nil, fmt.Errorf("error assigning source symbols: %w", err)
	}

	encoder.coeffLookupByVariantID = make(map[string]map[uint8][][]byte)
	encoder.makeCoefficientLUTPerVariantID()

	return encoder, nil
}

func CalculateEncodingParameters(blockSize int, encoderConfig *ETSIConfig) (EncodingParameters, error) {
	blockNumSymbols := 0
	for _, blockSizeMap := range encoderConfig.BlockSizeToBlockNumSymbolsMaps {
		if blockSize >= *blockSizeMap.BlockSizeMin && blockSize <= *blockSizeMap.BlockSizeMax {
			blockNumSymbols = *blockSizeMap.BlockNumSymbols
			break
		}
	}

	if blockNumSymbols == 0 {
		return EncodingParameters{}, fmt.Errorf("no valid `blockSizeToBlockNumSymbolsMaps` entry found for block size %d", blockSize)
	}
	if blockNumSymbols > 255 {
		return EncodingParameters{}, fmt.Errorf("blockNumSymbols (%d) exceeds maximum allowed value (255)", blockNumSymbols)
	}

	return CalculateEncodingParametersFixedBlockNumSymbols(blockSize, uint8(blockNumSymbols))
}

// CalculateEncodingParametersFixedBlockNumSymbols calculates the coding parameters
// given the size of the original data block and a fixed `blockNumSymbols`.
func CalculateEncodingParametersFixedBlockNumSymbols(blockSize int, blockNumSymbols uint8) (EncodingParameters, error) {
	if err := checkValidBlockSize(blockSize); err != nil {
		return EncodingParameters{}, err
	}
	blockSizeUint32 := uint32(blockSize)

	if err := checkValidBlockNumSymbols(int(blockNumSymbols)); err != nil {
		return EncodingParameters{}, fmt.Errorf("calculating blockNumSymbols: %w", err)
	}

	symbolSize, err := calculateSymbolSize(blockNumSymbols, blockSizeUint32)
	if err != nil {
		return EncodingParameters{}, fmt.Errorf("calculating symbolSize: %w", err)
	}

	packetSize, err := calculatePacketSize(blockNumSymbols, symbolSize)
	if err != nil {
		return EncodingParameters{}, fmt.Errorf("calculating packet size: %w", err)
	}

	paddingSize, err := calculatePaddingSize(symbolSize, blockSizeUint32, blockNumSymbols)
	if err != nil {
		return EncodingParameters{}, fmt.Errorf("calculating paddingSize: %w", err)
	}

	encParams := EncodingParameters{
		PacketSize:      packetSize,
		BlockNumSymbols: blockNumSymbols,
		BlockSize:       blockSizeUint32,
		SymbolSize:      symbolSize,
		PaddingSize:     paddingSize,
	}
	return encParams, nil
}

// calculatePaddingSize returns the number of bytes that are needed to be added
// to a source block (length `blockSize`) in order to ensure that it can evenly
// split into `blockNumSymbols` symbols of `symbolSize` bytes each.
func calculatePaddingSize(symbolSize, blockSize uint32, blockNumSymbols byte) (uint32, error) {
	capacityOfAllSymbols := int(symbolSize) * int(blockNumSymbols)
	paddingSize := capacityOfAllSymbols - int(blockSize)

	if paddingSize < 0 {
		return 0, fmt.Errorf("paddingSize was negative: %d", paddingSize)
	} else if paddingSize > math.MaxUint32 {
		return 0, fmt.Errorf("paddingSize too big for a uint32: %d", paddingSize)
	}

	return uint32(paddingSize), nil
}
