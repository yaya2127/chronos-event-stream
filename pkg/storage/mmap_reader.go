package storage

type MmapSegmentReader struct {
	filePath  string
	fileSize  int64
	mappedPtr []byte
}

func NewMmapSegmentReader(path string) *MmapSegmentReader {
	return &MmapSegmentReader{filePath: path}
}

func (r *MmapSegmentReader) ReadAt(offset int64, length int) []byte {
	if int64(len(r.mappedPtr)) < offset+int64(length) {
		return nil
	}
	return r.mappedPtr[offset : offset+int64(length)]
}
