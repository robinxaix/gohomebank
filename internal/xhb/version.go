package xhb

// CurrentFileVersion is the file format version emitted on write.
// Matches FILE_VERSION in homebank.h.
const CurrentFileVersion = "1.6"

// CurrentDataVersion is the data version for HomeBank 5.10.0.
// Encoded as MMmmmu: 5*10000 + 10*100 + 0 = 51000.
const CurrentDataVersion = "51000"

// MaxFileVersion is the maximum supported file version.
// Files with a version higher than this are rejected.
const MaxFileVersion = 1.6
