package atproto

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"slices"
	"strings"

	"anhgelus.world/go-cbor"
)

// CIDVersion is the supported [CID] version.
const CIDVersion uint = 1

var (
	base32encoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").
			WithPadding(base32.NoPadding)
	base64encoding = base64.StdEncoding.WithPadding(base64.NoPadding)
)

// CIDEncoding describes how [CID] is encoded.
type CIDEncoding interface {
	// Encode a [CID] bytes into a string.
	Encode(CID) string
	// Decode returns a [CID] from bytes.
	Decode([]byte) (*CID, error)
}

type ErrCannotDecodeAs struct {
	base string
}

func (err ErrCannotDecodeAs) Error() string {
	return "cannot decode string as " + err.base
}

type CIDEncodingBase32 struct{}

func (enc CIDEncodingBase32) Encode(c CID) string {
	b := c.AsBytes()
	var sb strings.Builder
	sb.Grow(1 + len(b))
	sb.WriteRune('b')
	sb.WriteString(base32encoding.EncodeToString(b))
	return sb.String()
}

func (enc CIDEncodingBase32) Decode(b []byte) (*CID, error) {
	if len(b) < 2 || b[0] != 'b' {
		return nil, ErrCannotDecodeAs{"base32"}
	}
	cp, err := base32encoding.DecodeString(string(b[1:]))
	if err != nil {
		return nil, err
	}
	return ParseCID(cp)
}

var cidEncodings = map[byte]CIDEncoding{'b': CIDEncodingBase32{}}

// CIDCodec is the content codec of the [CID].
type CIDCodec uint

const (
	CIDCodecRaw  CIDCodec = 0x55
	CIDCodecCBOR CIDCodec = 0x71
)

var cidCodecs = []CIDCodec{CIDCodecRaw, CIDCodecCBOR}

// CIDHashType indicates the hash function used in the [CID].
type CIDHashType uint

const (
	CIDHashSha256 CIDHashType = 0x12
)

var cidHashes = map[CIDHashType]uint{
	CIDHashSha256: 32,
}

// CID is a DASL Content ID.
//
// See [ParseCID] to parse it from bytes.
// See [CIDAsString] to marshal/unmarshal as string.
// See [CIDLink] to marshal/unmarshal as cid-link.
type CID struct {
	Version  uint
	Codec    CIDCodec
	HashType CIDHashType
	HashSize uint
	Digest   []byte
}

// Errors returned while parsing a [CID].
var (
	ErrNotCID                 = errors.New("not a CID")
	ErrUnsupportedCIDVersion  = errors.New("unsupported CID version")
	ErrUnsupportedCIDCodec    = errors.New("unsupported CID codec")
	ErrUnsupportedCIDHash     = errors.New("unsupported CID hash")
	ErrUnsupportedCIDEncoding = errors.New("unsupported CID encoding")
	// ErrCannotParseCID is returned by [ParseCID] if an error occurs.
	ErrCannotParseCID = errors.New("cannot parse CID")
)

// ParseCID from bytes.
//
// See [ParseCIDString] to extract it from a string.
func ParseCID(b []byte) (*CID, error) {
	if len(b) < 5 {
		return nil, fmt.Errorf("%w: %w", ErrCannotParseCID, ErrNotCID)
	}
	var c CID
	c.Version = uint(b[0])
	if c.Version != CIDVersion {
		return nil, fmt.Errorf("%w: %w", ErrCannotParseCID, ErrUnsupportedCIDVersion)
	}
	c.Codec = CIDCodec(b[1])
	if !slices.Contains(cidCodecs, c.Codec) {
		return nil, fmt.Errorf("%w: %w", ErrCannotParseCID, ErrUnsupportedCIDCodec)
	}
	c.HashType = CIDHashType(b[2])
	size, ok := cidHashes[c.HashType]
	if !ok {
		return nil, fmt.Errorf("%w: %w", ErrCannotParseCID, ErrUnsupportedCIDHash)
	}
	c.HashSize = uint(b[3])
	next := b[4:]
	if len(next) != int(c.HashSize) || size != c.HashSize {
		return nil, fmt.Errorf("%w: %w", ErrCannotParseCID, ErrNotCID)
	}
	c.Digest = next
	return &c, nil
}

// AsBytes returns bytes representation of the [CID].
func (c CID) AsBytes() []byte {
	b := make([]byte, 4+c.HashSize)
	b[0] = byte(c.Version)
	b[1] = byte(c.Codec)
	b[2] = byte(c.HashType)
	b[3] = byte(c.HashSize)
	for i, v := range c.Digest {
		b[i+4] = v
	}
	return b
}

// AsString returns the string representation of the [CID] using the specified encoder.
func (c CID) AsString(enc CIDEncoding) string {
	return enc.Encode(c)
}

// String is [CID.AsString] with the default encoding ([CIDEncodingBase32]).
func (c CID) String() string {
	return c.AsString(CIDEncodingBase32{})
}

// CIDAsString marshals and unmarshals a [CID] as a string with the default encoding.
//
// Used as ATProto string field type with format cid.
//
// See [CID.String] for more information.
type CIDAsString CID

func ParseCIDString(s string) (*CIDAsString, error) {
	enc, ok := cidEncodings[s[0]]
	if !ok {
		return nil, ErrUnsupportedCIDEncoding
	}
	cid, err := enc.Decode([]byte(s))
	if err != nil {
		return nil, err
	}
	return (*CIDAsString)(cid), nil
}

func (c CIDAsString) CID() CID {
	return CID(c)
}

func (c CIDAsString) String() string {
	return c.CID().String()
}

func (c CIDAsString) MarshalJSONTo(out *jsontext.Encoder) error {
	return out.WriteToken(jsontext.String(c.String()))
}

func (c *CIDAsString) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	val, err := in.ReadToken()
	if err != nil {
		return err
	}
	if val.Kind() != jsontext.KindString {
		return errors.New("invalid format: expected a string, not " + val.Kind().String())
	}
	cid, err := ParseCIDString(val.String())
	if err != nil {
		return err
	}
	*c = *cid
	return nil
}

// CIDLink marshals and unmarshals a [CID] as ATProto Lexicon type cid-link.
type CIDLink CID

func (c CIDLink) CID() CID {
	return CID(c)
}

func (c CIDLink) String() string {
	return c.CID().String()
}

func (c CIDLink) MarshalJSONTo(out *jsontext.Encoder) error {
	err := out.WriteToken(jsontext.BeginObject)
	if err != nil {
		return err
	}
	err = out.WriteToken(jsontext.String("$link"))
	err = out.WriteToken(jsontext.String(CIDAsString(c).String()))
	return out.WriteToken(jsontext.EndObject)
}

func (c *CIDLink) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	val, err := in.ReadToken()
	if err != nil {
		return err
	}
	if val.Kind() != jsontext.KindBeginObject {
		return errors.New("invalid CIDLink")
	}
	val, err = in.ReadToken()
	if val.Kind() != jsontext.KindString {
		return jsontext.ErrNonStringName
	}
	if val.String() != "$link" {
		return errors.New("invalid CIDLink")
	}
	var s CIDAsString
	err = s.UnmarshalJSONFrom(in)
	if err != nil {
		return err
	}
	*c = CIDLink(s)
	val, err = in.ReadToken()
	if err != nil {
		return err
	}
	if val.Kind() != jsontext.KindEndObject {
		return errors.New("invalid CIDLink")
	}
	return nil
}

func (c CIDLink) Tag() uint64 {
	return 42
}

func (c CIDLink) Content() any {
	return c.CID().AsBytes()
}

func (c *CIDLink) UnmarshalCBOR(tag uint64, r *cbor.ByteReader) ([]byte, error) {
	if tag != c.Tag() {
		return nil, fmt.Errorf("%w: tag %d is not a CID link (tag %d)", cbor.ErrInvalidType, tag, c.Tag())
	}
	var raw []byte
	rest, err := cbor.Unmarshal(r.Drain(), &raw)
	if err != nil {
		return nil, err
	}
	r.Reset(rest)
	decoded, err := ParseCID(raw)
	if err != nil {
		return nil, err
	}
	*c = CIDLink(*decoded)
	return rest, nil
}

// CIDBytes marshals and unmarshals a [CID] like [CIDLink], but with $bytes instead of $link.
type CIDBytes CID

func (c CIDBytes) CID() CID {
	return CID(c)
}

func (c CIDBytes) String() string {
	return c.CID().String()
}

func (c CIDBytes) MarshalJSONTo(out *jsontext.Encoder) error {
	err := out.WriteToken(jsontext.BeginObject)
	if err != nil {
		return err
	}
	err = out.WriteToken(jsontext.String("$bytes"))
	if err != nil {
		return err
	}
	err = out.WriteToken(jsontext.String(base64encoding.EncodeToString(c.CID().AsBytes())))
	if err != nil {
		return err
	}
	return out.WriteToken(jsontext.EndObject)
}

func (c CIDBytes) MarshalCBOR() ([]byte, error) {
	return cbor.Marshal(c.CID().AsBytes())
}

func (c *CIDBytes) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	tok, err := in.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != jsontext.KindBeginObject {
		return errors.New("invalid CIDBytes")
	}
	tok, err = in.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != jsontext.KindString {
		return jsontext.ErrNonStringName
	}
	if tok.String() != "$bytes" {
		return errors.New("invalid CIDBytes")
	}
	tok, err = in.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != jsontext.KindString {
		return errors.New("invalid CIDBytes")
	}
	raw, err := base64encoding.DecodeString(tok.String())
	if err != nil {
		return err
	}
	cid, err := ParseCID(raw)
	if err != nil {
		return err
	}
	*c = CIDBytes(*cid)
	return nil
}

func (c *CIDBytes) UnmarshalCBOR(b []byte) ([]byte, error) {
	var raw []byte
	rest, err := cbor.Unmarshal(b, &raw)
	if err != nil {
		return nil, err
	}
	cid, err := ParseCID(raw)
	if err != nil {
		return nil, err
	}
	*c = CIDBytes(*cid)
	return rest, nil
}
