package network

import (
	"net/http"
	"time"

	"github.com/andrewbytecoder/nmq/pkg/httpclient"
)

type HttpClient interface {
	Send(request *http.Request, timeout time.Duration) (int, []byte, error)
	SendRaw(request *http.Request, timeout time.Duration) (*http.Response, error)
	SendRequestReturnEntity(request *http.Request, timeout time.Duration) (*httpclient.EntityResponse, error)
}
