package publicapi

import (
	"bufio"
	"context"
	"errors"
	"io"

	"github.com/labstack/echo/v5"
	"github.com/reearth/reearthx/log"
)

// streamBufferSize is how much output stream holds back before the response
// starts.
const streamBufferSize = 32 * 1024

// stream lets export write straight to the response, as in Echo's streaming
// response recipe (https://echo.labstack.com/cookbook/streaming-response/),
// so the export is never held in memory as a whole.
//
// The first streamBufferSize bytes are held back before anything reaches the
// response. The exporters write their opening bytes (e.g. `{"results":[`)
// before the first database query, so without this a failing first query
// would only be noticed after the 200 status was sent.
//
// The content type is set up front, and Echo sends the 200 status with the
// first write that reaches the response. If export fails before that (e.g.
// not found, or a failing first query), the held-back output is dropped, the
// content type is removed again and the error is returned, so the caller can
// send its usual error response. Once the response has started its status
// can no longer change: the error is logged and the response ends there.
func stream(c *echo.Context, contentType string, export func(io.Writer) error) error {
	res := c.Response()
	res.Header().Set(echo.HeaderContentType, contentType)

	bw := bufio.NewWriterSize(res, streamBufferSize)
	err := export(bw)
	if err == nil {
		err = bw.Flush()
	}
	if err == nil {
		return nil
	}

	if r, _ := echo.UnwrapResponse(res); r == nil || !r.Committed {
		res.Header().Del(echo.HeaderContentType)
		return err
	}

	ctx := c.Request().Context()
	if !errors.Is(err, context.Canceled) && ctx.Err() == nil {
		log.Errorfc(ctx, "publicapi: export failed after the response started: %v", err)
	}
	return nil
}
