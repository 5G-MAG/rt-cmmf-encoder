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

package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/5G-MAG/rt-cmmf-encoder/cmmf_encoder"
)

// isValidFile checks whether a given file is valid: i.e. exists, and is not a directory
func isValidFile(filename string, expectDir bool) error {
	fStat, err := os.Stat(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("file %s does not exist", filename)
		}
	}

	if !expectDir && fStat.IsDir() {
		return fmt.Errorf("%s is a directory, expected a file", filename)
	}
	if expectDir && !fStat.IsDir() {
		return fmt.Errorf("%s is not directory, expected a directory", filename)
	}

	return nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	pathEncoderConfigFile := flag.String("enc-config", "", "path to the encoder config file")
	pathSourceContentFile := flag.String("src-content", "", "path to the source content file")
	pathEncodedOutputDir := flag.String("enc-output-dir", "", "path to the directory into which the encoded files will be written")
	flag.Parse()

	if *pathEncoderConfigFile == "" || *pathSourceContentFile == "" || *pathEncodedOutputDir == "" {
		flag.Usage()
		os.Exit(1)
	}

	if err := isValidFile(*pathSourceContentFile, false); err != nil {
		logger.Error("source content file is not valid", "file", *pathSourceContentFile, "error", err)
		os.Exit(1)
	}

	sourceBytes, err := os.ReadFile(*pathSourceContentFile)
	if err != nil {
		logger.Error("failed to open source content file", "file", *pathSourceContentFile, "error", err)
		os.Exit(1)
	}
	sourceBytesReader := bytes.NewReader(sourceBytes)

	// read in the encoder configuration parameters from the JSON file
	if err := isValidFile(*pathEncoderConfigFile, false); err != nil {
		logger.Error("encoding config file is not valid", "file", *pathEncoderConfigFile, "error", err)
		os.Exit(1)
	}

	configFileBytes, err := os.ReadFile(*pathEncoderConfigFile)
	if err != nil {
		logger.Error("error reading config file", "file", *pathEncoderConfigFile, "error", err)
		os.Exit(1)
	}

	encConfigFileReader := bytes.NewReader(configFileBytes)
	enc, err := cmmf_encoder.NewETSIEncoder(sourceBytesReader, encConfigFileReader)
	if err != nil {
		logger.Error("error creating encoder", "error", err)
		os.Exit(1)
	}

	if err := isValidFile(*pathEncodedOutputDir, true); err != nil {
		logger.Error("encoding output dir is not valid", "dir_path", *pathEncodedOutputDir, "error", err)
		os.Exit(1)
	}

	// write the encoded bitstream, 3 variants
	bitstreamVariants := []string{"cmmf-a", "cmmf-b", "cmmf-c"}
	for _, bitstreamVariant := range bitstreamVariants {
		outFileName := fmt.Sprintf(
			"%s/%s.%s",
			*pathEncodedOutputDir,
			filepath.Base(*pathSourceContentFile),
			bitstreamVariant,
		)
		outFile, err := os.Create(outFileName)
		if err != nil {
			logger.Error("error creating output file", "file", outFileName, "error", err)
		}

		err = enc.EncodeVariant(bitstreamVariant, outFile)
		if err != nil {
			logger.Error("error encoding a CMMF bitstream variant", "variant", bitstreamVariant, "error", err)
			os.Exit(1)
		}

		err = outFile.Close()
		if err != nil {
			logger.Error("error closing output file", "file", outFileName, "error", err)
		}
	}

}
