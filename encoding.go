package xrpc

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"reflect"
	"strings"
	"time"

	"anhgelus.world/go-cbor"
	"anhgelus.world/xrpc/atproto"
)

// ErrCBORNotEmpty indicates that the CBOR returned contains more than needed.
var ErrCBORNotEmpty = errors.New("invalid cbor: not empty after being parsed")

// JSONOptions specificies how to encode a value into JSON by returning options.
type JSONOptions interface {
	JSONOptions() json.Options
}

// Marshal a [Record] into a JSON or into a CBOR.
//
// See [JSONOptions].
func Marshal(v any, toCBOR bool) ([]byte, error) {
	if toCBOR {
		return cbor.Marshal(v)
	}
	mRec := json.MarshalToFunc(func(out *jsontext.Encoder, v Record) error {
		err := out.WriteToken(jsontext.BeginObject)
		if err != nil {
			return err
		}
		val := reflect.ValueOf(v)
		for val.Kind() == reflect.Pointer {
			val = val.Elem()
		}
		opts := make([]json.Options, 1, 2)
		opts[0] = out.Options()
		if o, ok := v.(JSONOptions); ok && o.JSONOptions() != nil {
			opts = append(opts, o.JSONOptions())
		}
		for f, v := range val.Fields() {
			if !f.IsExported() {
				continue
			}
			key, ok := f.Tag.Lookup("json")
			if !ok {
				key = f.Name
			}
			if strings.Contains(key, ",") {
				panic("xrpc.Marshal doesn't support json args")
			}
			err = out.WriteToken(jsontext.String(key))
			if err != nil {
				return err
			}
			err = json.MarshalEncode(out, v.Interface(), opts...)
			if err != nil {
				return err
			}
		}
		err = out.WriteToken(jsontext.String("$type"))
		if err != nil {
			return err
		}
		err = out.WriteToken(jsontext.String(v.Collection().String()))
		if err != nil {
			return err
		}
		return out.WriteToken(jsontext.EndObject)
	})
	mTime := json.MarshalToFunc(func(out *jsontext.Encoder, v time.Time) error {
		return out.WriteToken(jsontext.String(v.Format(atproto.TimeFormat)))
	})
	m := json.JoinMarshalers(mRec, mTime)
	return json.Marshal(v, json.WithMarshalers(m))
}

// Unmarshal is helper wrapping [json.Unmarshal] and [cbor.Unmarshal].
func Unmarshal(b []byte, useCbor bool, v any) error {
	if !useCbor {
		return json.Unmarshal(b, v)
	}
	rest, err := cbor.Unmarshal(b, v)
	if err != nil {
		return err
	}
	if len(rest) != 0 {
		return ErrCBORNotEmpty
	}
	return nil
}
