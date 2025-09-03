package parser

import (
	"bytes"
	"driver-searcher/utility"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/fatih/color"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type imageDOSHeader struct {
	EMagic    uint16
	ECblp     uint16
	ECp       uint16
	ECrlc     uint16
	ECparhdr  uint16
	EMinalloc uint16
	EMaxalloc uint16
	ESs       uint16
	ESp       uint16
	ECsum     uint16
	EIp       uint16
	ECs       uint16
	ELfarlc   uint16
	EOvno     uint16
	ERes      [4]uint16
	EOemid    uint16
	EOeminfo  uint16
	ERes2     [10]uint16
	ELfanew   int32
}

type imageFileHeader struct {
	Machine              uint16
	NumberOfSections     uint16
	TimeDateStamp        uint32
	PointerToSymbolTable uint32
	NumberOfSymbols      uint32
	SizeOfOptionalHeader uint16
	Characteristics      uint16
}

type imageDataDirectory struct {
	VirtualAddress uint32
	Size           uint32
}

type imageOptionalHeader32 struct {
	Magic                       uint16
	MajorLinkerVersion          byte
	MinorLinkerVersion          byte
	SizeOfCode                  uint32
	SizeOfInitializedData       uint32
	SizeOfUninitializedData     uint32
	AddressOfEntryPoint         uint32
	BaseOfCode                  uint32
	BaseOfData                  uint32
	ImageBase                   uint32
	SectionAlignment            uint32
	FileAlignment               uint32
	MajorOperatingSystemVersion uint16
	MinorOperatingSystemVersion uint16
	MajorImageVersion           uint16
	MinorImageVersion           uint16
	MajorSubsystemVersion       uint16
	MinorSubsystemVersion       uint16
	Win32VersionValue           uint32
	SizeOfImage                 uint32
	SizeOfHeaders               uint32
	CheckSum                    uint32
	Subsystem                   uint16
	DllCharacteristics          uint16
	SizeOfStackReserve          uint32
	SizeOfStackCommit           uint32
	SizeOfHeapReserve           uint32
	SizeOfHeapCommit            uint32
	LoaderFlags                 uint32
	NumberOfRvaAndSizes         uint32
	DataDirectory               [16]imageDataDirectory
}

type imageOptionalHeader64 struct {
	Magic                       uint16
	MajorLinkerVersion          byte
	MinorLinkerVersion          byte
	SizeOfCode                  uint32
	SizeOfInitializedData       uint32
	SizeOfUninitializedData     uint32
	AddressOfEntryPoint         uint32
	BaseOfCode                  uint32
	ImageBase                   uint64
	SectionAlignment            uint32
	FileAlignment               uint32
	MajorOperatingSystemVersion uint16
	MinorOperatingSystemVersion uint16
	MajorImageVersion           uint16
	MinorImageVersion           uint16
	MajorSubsystemVersion       uint16
	MinorSubsystemVersion       uint16
	Win32VersionValue           uint32
	SizeOfImage                 uint32
	SizeOfHeaders               uint32
	CheckSum                    uint32
	Subsystem                   uint16
	DllCharacteristics          uint16
	SizeOfStackReserve          uint64
	SizeOfStackCommit           uint64
	SizeOfHeapReserve           uint64
	SizeOfHeapCommit            uint64
	LoaderFlags                 uint32
	NumberOfRvaAndSizes         uint32
	DataDirectory               [16]imageDataDirectory
}

type imageSectionHeader struct {
	Name                 [8]byte
	VirtualSize          uint32
	VirtualAddress       uint32
	SizeOfRawData        uint32
	PointerToRawData     uint32
	PointerToRelocations uint32
	PointerToLinenumbers uint32
	NumberOfRelocations  uint16
	NumberOfLinenumbers  uint16
	Characteristics      uint32
}

type imageImportDescriptor struct {
	OriginalFirstThunk uint32 // RVA (or Characteristics)
	TimeDateStamp      uint32
	ForwarderChain     uint32
	Name               uint32 // RVA to dll name
	FirstThunk         uint32 // RVA to IAT
}

const (
	peSignature                   = 0x00004550 // "PE\000\000"
	IMAGE_DIRECTORY_ENTRY_IMPORT  = 1
	IMAGE_NT_OPTIONAL_HDR32_MAGIC = 0x10b
	IMAGE_NT_OPTIONAL_HDR64_MAGIC = 0x20b
)

type peFile struct {
	data     []byte
	fh       imageFileHeader
	oh32     *imageOptionalHeader32
	oh64     *imageOptionalHeader64
	sections []imageSectionHeader
	is64     bool
}

func readAt[T any](r *bytes.Reader, off int64, out *T) error {
	if _, err := r.Seek(off, io.SeekStart); err != nil {
		return err
	}
	return binary.Read(r, binary.LittleEndian, out)
}

func readBytes(r *bytes.Reader, off int64, n int) ([]byte, error) {
	if _, err := r.Seek(off, io.SeekStart); err != nil {
		return nil, err
	}
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

func readCStringAt(data []byte, off int64) (string, error) {
	if off < 0 || off >= int64(len(data)) {
		return "", errors.New("cstr off out of range")
	}
	end := off
	for end < int64(len(data)) && data[end] != 0 {
		end++
	}
	return string(data[off:end]), nil
}

func parsePE(path string) (*peFile, error) {
	d, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rd := bytes.NewReader(d)

	var dos imageDOSHeader
	if err := readAt(rd, 0, &dos); err != nil {
		return nil, err
	}
	if dos.EMagic != 0x5A4D { // "MZ"
		return nil, errors.New("not a PE (missing MZ)")
	}

	// NT headers
	var sig uint32
	if err := readAt(rd, int64(dos.ELfanew), &sig); err != nil {
		return nil, err
	}
	if sig != peSignature {
		return nil, errors.New("not a PE (missing PE signature)")
	}

	var fh imageFileHeader
	if err := readAt(rd, int64(dos.ELfanew)+4, &fh); err != nil {
		return nil, err
	}

	// Optional header magic to know 32/64
	ohOff := int64(dos.ELfanew) + 4 + int64(binary.Size(fh))
	var magic uint16
	if err := readAt(rd, ohOff, &magic); err != nil {
		return nil, err
	}

	pf := &peFile{data: d, fh: fh}
	switch magic {
	case IMAGE_NT_OPTIONAL_HDR32_MAGIC:
		var oh imageOptionalHeader32
		if err := readAt(rd, ohOff, &oh); err != nil {
			return nil, err
		}
		pf.oh32 = &oh
		pf.is64 = false
	case IMAGE_NT_OPTIONAL_HDR64_MAGIC:
		var oh imageOptionalHeader64
		if err := readAt(rd, ohOff, &oh); err != nil {
			return nil, err
		}
		pf.oh64 = &oh
		pf.is64 = true
	default:
		return nil, fmt.Errorf("unknown optional header magic: 0x%x", magic)
	}

	// Section headers start after OptionalHeader
	secOff := ohOff + int64(fh.SizeOfOptionalHeader)
	sections := make([]imageSectionHeader, fh.NumberOfSections)
	for i := range sections {
		if err := readAt(rd, secOff+int64(i*binary.Size(imageSectionHeader{})), &sections[i]); err != nil {
			return nil, err
		}
	}
	pf.sections = sections
	return pf, nil
}

func (pf *peFile) rvaToOff(rva uint32) (int64, error) {
	// headers
	var sizeOfHeaders uint32
	if pf.is64 {
		sizeOfHeaders = pf.oh64.SizeOfHeaders
	} else {
		sizeOfHeaders = pf.oh32.SizeOfHeaders
	}
	if rva < sizeOfHeaders {
		return int64(rva), nil
	}
	for _, s := range pf.sections {
		va := s.VirtualAddress
		vsz := s.VirtualSize
		rawsz := s.SizeOfRawData
		span := vsz
		if rawsz > span {
			span = rawsz
		}
		if rva >= va && rva < va+span {
			return int64(s.PointerToRawData + (rva - va)), nil
		}
	}
	return 0, fmt.Errorf("rva 0x%x not in any section", rva)
}

func (pf *peFile) importDir() (imageDataDirectory, bool) {
	if pf.is64 {
		if pf.oh64.NumberOfRvaAndSizes <= IMAGE_DIRECTORY_ENTRY_IMPORT {
			return imageDataDirectory{}, false
		}
		return pf.oh64.DataDirectory[IMAGE_DIRECTORY_ENTRY_IMPORT], true
	}
	if pf.oh32.NumberOfRvaAndSizes <= IMAGE_DIRECTORY_ENTRY_IMPORT {
		return imageDataDirectory{}, false
	}
	return pf.oh32.DataDirectory[IMAGE_DIRECTORY_ENTRY_IMPORT], true
}

func (pf *peFile) parseImports() (map[string][]string, error) {
	dir, ok := pf.importDir()
	if !ok || dir.VirtualAddress == 0 || dir.Size == 0 {
		return map[string][]string{}, nil // no imports
	}

	startOff, err := pf.rvaToOff(dir.VirtualAddress)
	if err != nil {
		return nil, err
	}

	imports := make(map[string][]string)
	reader := bytes.NewReader(pf.data)

	// Iterate IMAGE_IMPORT_DESCRIPTORs until zeroed entry
	descSize := binary.Size(imageImportDescriptor{})
	for i := 0; ; i++ {
		var desc imageImportDescriptor
		if err := readAt(reader, startOff+int64(i*descSize), &desc); err != nil {
			return nil, err
		}
		if desc.OriginalFirstThunk == 0 && desc.FirstThunk == 0 && desc.Name == 0 {
			break
		}
		nameOff, err := pf.rvaToOff(desc.Name)
		if err != nil {
			return nil, err
		}
		dllName, err := readCStringAt(pf.data, nameOff)
		if err != nil {
			return nil, err
		}
		dllName = strings.ToLower(dllName)

		// Use OriginalFirstThunk if present, else FirstThunk
		thunkRVA := desc.OriginalFirstThunk
		if thunkRVA == 0 {
			thunkRVA = desc.FirstThunk
		}
		thunkOff, err := pf.rvaToOff(thunkRVA)
		if err != nil {
			return nil, err
		}

		funcs := []string{}
		if pf.is64 {
			for j := 0; ; j++ {
				var thunk uint64
				if err := readAt(reader, thunkOff+int64(j*8), &thunk); err != nil {
					return nil, err
				}
				if thunk == 0 {
					break
				}
				// Highest bit set => import by ordinal
				if (thunk >> 63) == 1 {
					ordinal := thunk & 0xFFFF
					funcs = append(funcs, fmt.Sprintf("#%d", ordinal))
				} else {
					hintNameOff, err := pf.rvaToOff(uint32(thunk))
					if err != nil {
						return nil, err
					}
					// IMAGE_IMPORT_BY_NAME: WORD Hint; CHAR Name[]
					name, err := readCStringAt(pf.data, hintNameOff+2)
					if err != nil {
						return nil, err
					}
					funcs = append(funcs, name)
				}
			}
		} else {
			for j := 0; ; j++ {
				var thunk uint32
				if err := readAt(reader, thunkOff+int64(j*4), &thunk); err != nil {
					return nil, err
				}
				if thunk == 0 {
					break
				}
				if (thunk >> 31) == 1 { // ordinal flag
					ordinal := thunk & 0xFFFF
					funcs = append(funcs, fmt.Sprintf("#%d", ordinal))
				} else {
					hintNameOff, err := pf.rvaToOff(thunk)
					if err != nil {
						return nil, err
					}
					name, err := readCStringAt(pf.data, hintNameOff+2)
					if err != nil {
						return nil, err
					}
					funcs = append(funcs, name)
				}
			}
		}
		imports[dllName] = funcs
	}

	return imports, nil
}

func SearchImports(path, serch4 string, copy bool) {
	pf, err := parsePE(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing PE: %s, err: %v\n", path, err)
		return
	}

	imps, err := pf.parseImports()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading imports: %v\n", err)
		os.Exit(3)
	}
	if len(imps) == 0 {
		fmt.Println("No imports found.")
		return
	}

	dlls := make([]string, 0, len(imps))
	for k := range imps {
		dlls = append(dlls, k)
	}
	for i := 0; i < len(dlls); i++ {
		for j := i + 1; j < len(dlls); j++ {
			if dlls[j] < dlls[i] {
				dlls[i], dlls[j] = dlls[j], dlls[i]
			}
		}
	}

	notFound := true
	firstCopy := true
	for _, dll := range dlls {
		funcs := imps[dll]
		for i := 0; i < len(funcs); i++ {
			for j := i + 1; j < len(funcs); j++ {
				if funcs[j] < funcs[i] {
					funcs[i], funcs[j] = funcs[j], funcs[i]
				}
			}
		}
		for _, fn := range funcs {
			ln := map[bool]string{true: "(PEx64) ", false: "(PEx32) "}[pf.is64] + dll + ":" + fn

			lnLower := strings.ToLower(ln)
			serch4Lower := strings.ToLower(serch4)

			if strings.Contains(lnLower, serch4Lower) {
				if copy && firstCopy {
					firstCopy = false
					utility.CopyFile(path, "./drivers/"+filepath.Base(path))
				}
				color.Green("[+] " + path + "\t" + ln)
				notFound = false
			}
		}
	}
	if notFound {
		fmt.Println("[404] " + serch4 + " not found in: " + path)
	}
}
