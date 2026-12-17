package fixtures

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

// Reported cases.

func discarded() {
	http.Get("http://example.com/") // MATCH /response body must be closed/
}

func blankResponse() error {
	_, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	return err
}

func onlyStatus() int {
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return 0
	}
	return resp.StatusCode
}

func readNotClosed() ([]byte, error) {
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return nil, err
	}
	return io.ReadAll(resp.Body)
}

func decodedNotClosed(v any) error {
	resp, err := http.DefaultClient.Do(&http.Request{}) // MATCH /response body must be closed/
	if err != nil {
		return err
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func printed() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	fmt.Print(resp)
	fmt.Print(resp.Body)
}

func reassigned() {
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return
	}
	fmt.Print(resp.Status)

	resp, err = http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return
	}
	fmt.Print(resp.Status)

	resp, _ = http.Get("http://example.com/")
	defer resp.Body.Close()
}

func fetch() (*http.Response, error) {
	return http.Get("http://example.com/")
}

func wrapperIgnored() {
	_, _ = fetch() // MATCH /response body must be closed/
}

func varDeclNotClosed() {
	var resp, _ = fetch() // MATCH /response body must be closed/
	if resp != nil {
		fmt.Println(resp.Header)
	}
}

func blankBodyAlias() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	_ = resp.Body
}

func inLoop(urls []string) {
	for _, u := range urls {
		resp, err := http.Get(u) // MATCH /response body must be closed/
		if err != nil {
			continue
		}
		fmt.Println(resp.Status)
	}
}

func readResponse(br *bufio.Reader) int {
	resp, err := http.ReadResponse(br, nil) // MATCH /response body must be closed/
	if err != nil {
		return 0
	}
	return resp.StatusCode
}

func ifInitNotClosed() {
	if resp, err := http.Get("http://example.com/"); err == nil { // MATCH /response body must be closed/
		fmt.Println(resp.Status)
	}
}

// Not reported cases.

func deferClose() error {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func plainClose() {
	resp, _ := http.Get("http://example.com/")
	resp.Body.Close()
}

func chainedClose() {
	must(http.Get("http://example.com/")).Body.Close()
}

func bodyAlias() {
	resp, _ := http.Get("http://example.com/")
	body := resp.Body
	defer body.Close()
}

func bodyAliasVar() {
	resp, _ := http.Get("http://example.com/")
	var body io.ReadCloser = resp.Body
	body.Close()
}

func closedInDeferredClosure() {
	resp, _ := http.Get("http://example.com/")
	defer func() {
		_ = resp.Body.Close()
	}()
}

func closedInClosureDeclaredBefore() {
	var resp *http.Response
	defer func() {
		if resp != nil {
			resp.Body.Close()
		}
	}()
	resp, _ = http.Get("http://example.com/")
}

func closedInsideClosure() {
	_ = func() {
		resp, _ := http.Get("http://example.com/")
		resp.Body.Close()
	}
}

func handle(resp *http.Response) {
	defer resp.Body.Close()
}

func passedToHelper() {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		panic(err)
	}
	handle(resp)
}

func deferredHelper() {
	resp, _ := http.Get("http://example.com/")
	defer handle(resp)
}

func closeQuietly(c io.Closer) {
	_ = c.Close()
}

func bodyPassedToCloser() {
	resp, _ := http.Get("http://example.com/")
	defer closeQuietly(resp.Body)
}

func returnedResponse() (*http.Response, error) {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func returnedBody() io.ReadCloser {
	resp, _ := http.Get("http://example.com/")
	return resp.Body
}

type holder struct {
	resp *http.Response
	body io.ReadCloser
}

func storedInField(h *holder) {
	h.resp, _ = http.Get("http://example.com/")
	resp, _ := http.Get("http://example.com/")
	h.body = resp.Body
}

func storedInStruct() holder {
	resp, _ := http.Get("http://example.com/")
	return holder{resp: resp}
}

func sentOnChannel(ch chan<- *http.Response) {
	resp, _ := http.Get("http://example.com/")
	ch <- resp
}

var globalResp *http.Response

func storedInGlobal() {
	globalResp, _ = http.Get("http://example.com/")
}

func argumentOfCall() {
	handle(must(http.Get("http://example.com/")))
}

func must(resp *http.Response, err error) *http.Response {
	if err != nil {
		panic(err)
	}
	return resp
}

func recorder() {
	w := httptest.NewRecorder()
	resp := w.Result()
	_, _ = io.ReadAll(resp.Body)
}

func assignedInBranches(useDefault bool, req *http.Request) error {
	var resp *http.Response
	var err error
	if useDefault {
		resp, err = http.DefaultTransport.RoundTrip(req)
	} else {
		resp, err = http.DefaultClient.Do(req)
	}
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func assignedInSwitch(kind int) {
	var resp *http.Response
	switch kind {
	case 0:
		resp, _ = http.Get("http://example.com/a")
	default:
		resp, _ = http.Get("http://example.com/b")
	}
	defer resp.Body.Close()
}

// bodyclose issue #1: a wrapper returns the response and the caller closes it.
func getWrapped() *http.Response {
	resp, _ := http.Get("http://example.com/")
	return resp
}

func closeWrapped() {
	resp := getWrapped()
	resp.Body.Close()
}

// bodyclose issue #3: the close result is used as an argument.
func closeResultPrinted() {
	resp, _ := http.DefaultClient.Do(&http.Request{})
	defer func() { fmt.Println(resp.Body.Close()) }()
}

func closeResultPassed() {
	resp, _ := http.Get("http://example.com/")
	defer func() { handleClose("test", resp.Body.Close()) }()
}

func handleClose(_ string, _ error) {}

// bodyclose issue #5: the body is drained, then closed.
func drainAndClose() {
	res, _ := http.Get("http://example.com/")
	defer func() {
		_, _ = io.Copy(io.Discard, res.Body)
		res.Body.Close()
	}()
}

// bodyclose issue #27: the body is returned as an io.Closer.
func returnedBodyAsCloser(url string) (io.Closer, error) {
	r, err := http.DefaultClient.Get(url)
	if err != nil {
		return nil, err
	}
	return r.Body, nil
}

// bodyclose issue #42: the response is stored in a struct field.
type myResponse struct {
	original *http.Response
}

func (r *myResponse) response() *http.Response {
	return r.original
}

func storedInFieldClosedViaMethod() {
	r := &myResponse{}
	r.original, _ = http.Get("http://example.com/")
	_ = r.response().Body.Close()
}

// bodyclose issue #52: http.ResponseController is not an *http.Response.
func responseController(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	_, _ = io.Copy(w, r.Body)
}

// bodyclose issue #61: the response is assigned in a branch and closed after it.
func assignedInIf(cond bool) {
	var resp *http.Response
	if cond {
		resp, _ = http.Get("http://example.com/")
	}
	defer resp.Body.Close()
}

func ifInitClosed() {
	if resp, err := http.Get("http://example.com/"); err == nil {
		defer resp.Body.Close()
	}
}

func closedInGoroutine() {
	resp, _ := http.Get("http://example.com/")
	go func() {
		resp.Body.Close()
	}()
}

func closeMethodValue() {
	resp, _ := http.Get("http://example.com/")
	closeFn := resp.Body.Close
	defer closeFn()
}

func closedInNamedClosure() {
	res, _ := http.Get("http://example.com/")
	closer := func() {
		res.Body.Close()
	}
	closer()
}

func passedToClosure() {
	res, _ := http.Get("http://example.com/")
	closer := func(r *http.Response) {
		r.Body.Close()
	}
	closer(res)
}

// Differences with bodyclose, by design: a body passed to a parameter with a Close method
// is assumed to be closed by the callee, even if the callee does not close it.
func passedToNoopCloser() {
	resp, _ := http.Get("http://example.com/") // bodyclose issue #4 reports this
	noop(resp.Body)
}

func noop(_ io.ReadCloser) {}

func wrappedAndDiscarded() {
	resp, _ := http.Get("http://example.com/") // bodyclose issue #4 reports this
	_ = http.MaxBytesReader(nil, resp.Body, 1024)
}

func passedToDeferredLiteral() {
	resp, _ := http.Get("http://example.com/") // bodyclose defer_crash reports this
	defer func(_ io.ReadCloser) {}(resp.Body)
}

func newResponse() *http.Response {
	r := new(http.Response)
	return r
}

// io.NopCloser cases.

func closedAfterNopCloser() ([]byte, error) {
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewReader(b))
	defer resp.Body.Close() // closes the no-op wrapper, the original body leaks
	return b, err
}

func deferredLiteralBeforeNopCloser() ([]byte, error) {
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return nil, err
	}
	defer func() {
		resp.Body.Close() // runs after the replacement, closes the no-op wrapper
	}()
	b, err := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return b, err
}

func returnedAfterNopCloserNotClosed() (*http.Response, error) {
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp, err
}

func replacedWithNoBody() int {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	resp.Body = http.NoBody
	defer resp.Body.Close()
	return resp.StatusCode
}

func bufferedResponse(url string) (*http.Response, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp, nil
}

func callerOfBufferedResponse() int {
	resp, err := bufferedResponse("http://example.com/") // the body is a no-op closer
	if err != nil {
		return 0
	}
	return resp.StatusCode
}

func deferredCloseBeforeNopCloser() (*http.Response, error) {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() // resp.Body is evaluated before the replacement
	b, err := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp, err
}

func aliasClosedAfterNopCloser() ([]byte, error) {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		return nil, err
	}
	body := resp.Body
	b, err := io.ReadAll(body)
	resp.Body = io.NopCloser(bytes.NewReader(b))
	defer body.Close()
	return b, err
}

func deferredLiteralAfterNopCloserOfOtherResponse() {
	resp, _ := http.Get("http://example.com/")
	defer func() {
		resp.Body.Close()
	}()
	other := new(http.Response)
	other.Body = io.NopCloser(bytes.NewReader(nil))
}

func delegatingWrapper() error {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		return err
	}
	resp.Body = struct {
		io.Reader
		io.Closer
	}{bufio.NewReader(resp.Body), resp.Body}
	defer resp.Body.Close()
	return nil
}

// Cases from real-world code.

// Like sandbox0-ai/sdk-go response_normalize.go and grafana harcapture.go:
// a helper reads and closes the body of a response parameter, then replaces it with a no-op closer.
func normalizeResponse(resp *http.Response) error {
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return nil
}

func callerOfNormalizeResponse() (*http.Response, error) {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		return nil, err
	}
	if err := normalizeResponse(resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Like projectdiscovery/rawhttp pipelineclient.go: the response is a value whose body does not need to be closed.
func rawResponse(r io.Reader) (*http.Response, error) {
	resp := http.Response{StatusCode: http.StatusOK, Header: make(http.Header)}
	resp.Body = io.NopCloser(r)
	return &resp, nil
}

func callerOfRawResponse(r io.Reader) int {
	resp, err := rawResponse(r)
	if err != nil {
		return 0
	}
	return resp.StatusCode
}

// Like kubernetes/apimachinery upgradeaware.go onewayRoundTripper: a literal response with a no-op body.
type fakeRoundTripper struct{}

func (fakeRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(&bytes.Buffer{}),
		Request:    req,
	}, nil
}

func callerOfFakeRoundTripper(req *http.Request) int {
	resp, err := fakeRoundTripper{}.RoundTrip(req)
	if err != nil {
		return 0
	}
	return resp.StatusCode
}

// Like kubernetes/apimachinery upgradeaware.go getResponse and its caller:
// the response is read from a tee reader, then written, which closes its body.
func readTeeResponse(r io.Reader) (*http.Response, []byte, error) {
	raw := bytes.NewBuffer(make([]byte, 0, 256))
	resp, err := http.ReadResponse(bufio.NewReader(io.TeeReader(r, raw)), nil)
	if err != nil {
		return nil, nil, err
	}
	return resp, raw.Bytes(), nil
}

func writtenResponse(r io.Reader, w io.Writer) bool {
	resp, _, err := readTeeResponse(r)
	if err != nil {
		return false
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = resp.Write(w) // closes the body
		return true
	}
	return false
}

func readResponseNotClosed(r io.Reader) int {
	resp, err := http.ReadResponse(bufio.NewReader(r), nil) // MATCH /response body must be closed/
	if err != nil {
		return 0
	}
	return resp.StatusCode
}

func teeNopCloserNotClosed(buf io.Writer) error {
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return err
	}
	resp.Body = io.NopCloser(io.TeeReader(resp.Body, buf))
	defer resp.Body.Close() // closes the no-op wrapper, the original body leaks
	_, err = io.ReadAll(resp.Body)
	return err
}

func teeDelegatingWrapper(buf io.Writer) error {
	resp, err := http.Get("http://example.com/")
	if err != nil {
		return err
	}
	resp.Body = struct {
		io.Reader
		io.Closer
	}{io.TeeReader(resp.Body, buf), resp.Body}
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	return err
}

// Aliases, conversions and parentheses.

func blankResponseAlias() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	_ = resp
}

func blankResponseVar() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	var _ = resp
}

func responseAliasNotClosed() int {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	r2 := resp
	return r2.StatusCode
}

func responseAliasCycleNotClosed() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	r2 := resp
	resp = r2
}

func responseCopyNotClosed() int {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	r := *resp
	return r.StatusCode
}

func convertedNotClosed() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	_ = any(resp)
	fmt.Print(any(resp))
}

func bodyConvertedNotClosed() ([]byte, error) {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	r := io.Reader(resp.Body)
	return io.ReadAll(r)
}

func printedWithBuiltin() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	println(resp)
	println(resp.Body)
}

func comparedInSwitch() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	switch resp {
	case nil:
		fmt.Println("no response")
	}
}

func parenthesizedReadNotClosed() ([]byte, error) {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	return io.ReadAll((resp.Body))
}

func parenthesizedNopCloser() {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	(resp).Body = io.NopCloser(nil)
	defer resp.Body.Close()
}

func responseAliasClosed() {
	resp, _ := http.Get("http://example.com/")
	r2 := resp
	defer r2.Body.Close()
}

func responseVarAliasClosed() {
	resp, _ := http.Get("http://example.com/")
	var r2 = resp
	defer r2.Body.Close()
}

func responseAliasReturned(urls []string) *http.Response {
	var last *http.Response
	for _, u := range urls {
		resp, err := http.Get(u)
		if err != nil {
			continue
		}
		last = resp
	}
	return last
}

func responseAliasInGlobal() {
	resp, _ := http.Get("http://example.com/")
	globalResp = resp
}

func responseCopyClosed() {
	resp, _ := http.Get("http://example.com/")
	r := *resp
	defer r.Body.Close()
}

func dereferencedClosed() {
	resp, _ := http.Get("http://example.com/")
	defer (*resp).Body.Close()
}

func convertedClosed() {
	resp, _ := http.Get("http://example.com/")
	defer io.Closer(resp.Body).Close()
}

func convertedPassedToCloser() {
	resp, _ := http.Get("http://example.com/")
	defer closeQuietly(io.Closer(resp.Body))
}

func convertedReturned() any {
	resp, _ := http.Get("http://example.com/")
	return any(resp)
}

func convertedAsserted() {
	resp, _ := http.Get("http://example.com/")
	r := io.Reader(resp.Body)
	if c, ok := r.(io.Closer); ok {
		defer c.Close()
	}
}

func appended(list []any) []any {
	resp, _ := http.Get("http://example.com/")
	list = append(list, resp)
	return list
}

func parenthesizedClosed() {
	resp, _ := http.Get("http://example.com/")
	defer (resp.Body).Close()
}

func parenthesizedResponseClosed() {
	resp, _ := http.Get("http://example.com/")
	defer ((resp).Body.Close)()
}

func parenthesizedPassedToHelper() {
	resp, _ := http.Get("http://example.com/")
	handle((resp))
}

func parenthesizedWrite(w io.Writer) {
	resp, _ := http.Get("http://example.com/")
	_ = (resp.Write)(w) // closes the body
}

// Named results.

func namedResult(url string) (resp *http.Response, err error) {
	resp, err = http.Get(url)
	return
}

func namedResultAlias(url string) (resp *http.Response, err error) {
	r, err := http.Get(url)
	resp = r
	return
}

func namedResultBody(url string) (body io.ReadCloser, err error) {
	r, err := http.Get(url)
	body = r.Body
	return
}

func namedResultNotReturned(url string) (resp *http.Response, err error) {
	resp, err = http.Get(url) // MATCH /response body must be closed/
	_ = func() {
		return // returns from the function literal only
	}
	return nil, err
}

// Reassignments and closures.

func reassignedBeforeClosure() {
	resp, _ := http.Get("http://example.com/a") // MATCH /response body must be closed/
	resp, _ = http.Get("http://example.com/b")
	defer func() {
		resp.Body.Close()
	}()
}

func reassignedInsideClosure() {
	resp, _ := http.Get("http://example.com/a") // MATCH /response body must be closed/
	defer func() {
		resp, _ = http.Get("http://example.com/b")
		resp.Body.Close()
	}()
}

func closedByClosureBeforeReassignment() {
	resp, _ := http.Get("http://example.com/a")
	closeBody := func() {
		resp.Body.Close()
	}
	closeBody()
	resp, _ = http.Get("http://example.com/b")
	closeBody()
}

func assignedInBranchesBeforeClosure(cond bool) {
	var resp *http.Response
	if cond {
		resp, _ = http.Get("http://example.com/a")
	} else {
		resp, _ = http.Get("http://example.com/b")
	}
	defer func() {
		resp.Body.Close()
	}()
}

func retriedBeforeClosure() {
	resp, err := http.Get("http://example.com/a")
	if err != nil {
		resp, _ = http.Get("http://example.com/b")
	}
	defer func() {
		resp.Body.Close()
	}()
}

// Replacements of the body in branches.

func replacedInIfClosedInElse(cond bool) {
	resp, _ := http.Get("http://example.com/")
	if cond {
		resp.Body = http.NoBody
	} else {
		resp.Body.Close()
	}
}

func replacedInCaseClosedInOther(kind int) {
	resp, _ := http.Get("http://example.com/")
	switch kind {
	case 0:
		resp.Body = http.NoBody
	default:
		resp.Body.Close()
	}
}

func replacedBeforeEarlyReturn(cond bool) *http.Response {
	resp, _ := http.Get("http://example.com/")
	if cond {
		resp.Body = http.NoBody
		return nil
	}
	return resp
}

func replacedInBranchWithDeferredClosure(cond bool) {
	resp, _ := http.Get("http://example.com/")
	defer func() {
		resp.Body.Close()
	}()
	if cond {
		resp.Body = http.NoBody
	}
}

func replacedAndClosedInBranch(cond bool) {
	resp, _ := http.Get("http://example.com/") // MATCH /response body must be closed/
	if cond {
		resp.Body = http.NoBody
		resp.Body.Close()
	}
}

func assignedAndReplacedInBranch(cond bool) {
	var resp *http.Response
	if cond {
		resp, _ = http.Get("http://example.com/") // MATCH /response body must be closed/
		resp.Body = http.NoBody
	}
	defer resp.Body.Close()
}

func assignedInElseIf(cond bool) {
	var resp *http.Response
	var err error
	if cond {
		resp, err = http.Get("http://example.com/a")
	} else if resp, err = http.Get("http://example.com/b"); err != nil {
		return
	}
	defer resp.Body.Close()
}

func assignedInForPost() {
	for resp, err := http.Get("http://example.com/a"); err == nil; resp, err = http.Get("http://example.com/b") {
		resp.Body.Close()
	}
}

// Functions that return a no-op body in some cases only.

func noBodyOrReal(offline bool, req *http.Request) (*http.Response, error) {
	if offline {
		return &http.Response{Body: http.NoBody}, nil
	}
	return http.DefaultClient.Do(req)
}

func callerOfNoBodyOrReal(req *http.Request) int {
	resp, _ := noBodyOrReal(false, req) // MATCH /response body must be closed/
	return resp.StatusCode
}

func bufferedOnError(req *http.Request) (*http.Response, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= http.StatusBadRequest {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(b))
	}
	return resp, nil
}

func callerOfBufferedOnError(req *http.Request) int {
	resp, _ := bufferedOnError(req) // MATCH /response body must be closed/
	return resp.StatusCode
}

func unrelatedNoBody(req *http.Request) (*http.Response, error) {
	fake := &http.Response{Body: http.NoBody}
	fmt.Println(fake.Status)
	return http.DefaultClient.Do(req)
}

func callerOfUnrelatedNoBody(req *http.Request) int {
	resp, _ := unrelatedNoBody(req) // MATCH /response body must be closed/
	return resp.StatusCode
}

func noBodyInClosureOnly(req *http.Request) (*http.Response, error) {
	_ = func() *http.Response {
		return &http.Response{Body: http.NoBody}
	}
	return http.DefaultClient.Do(req)
}

func callerOfNoBodyInClosureOnly(req *http.Request) int {
	resp, _ := noBodyInClosureOnly(req) // MATCH /response body must be closed/
	return resp.StatusCode
}

func nopThenWrapped(req *http.Request) (*http.Response, error) {
	resp := &http.Response{Body: http.NoBody}
	real, err := http.DefaultClient.Do(req)
	resp.Body = real.Body
	return resp, err
}

func callerOfNopThenWrapped(req *http.Request) int {
	resp, _ := nopThenWrapped(req) // MATCH /response body must be closed/
	return resp.StatusCode
}

func recursiveResponse(n int) *http.Response {
	if n > 0 {
		return recursiveResponse(n - 1)
	}
	return globalResp
}

func callerOfRecursiveResponse() int {
	resp := recursiveResponse(1) // MATCH /response body must be closed/
	return resp.StatusCode
}

// Functions that always return a no-op body.

func nopThenOtherAssignment() *http.Response {
	resp := new(http.Response)
	resp.Body = io.NopCloser(&bytes.Buffer{})
	resp.StatusCode = http.StatusOK
	return resp
}

func callerOfNopThenOtherAssignment() int {
	resp := nopThenOtherAssignment()
	return resp.StatusCode
}

func nopInAllBranches(cached bool, req *http.Request) (resp *http.Response, err error) {
	if cached {
		resp = &http.Response{Body: http.NoBody}
	} else {
		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(b))
	}
	return
}

func callerOfNopInAllBranches(req *http.Request) int {
	resp, _ := nopInAllBranches(true, req)
	return resp.StatusCode
}

func nopViaHelper(r io.Reader) (*http.Response, error) {
	return rawResponse(r)
}

func callerOfNopViaHelper(r io.Reader) int {
	resp, _ := nopViaHelper(r)
	return resp.StatusCode
}

func nopViaAlias() *http.Response {
	resp := &http.Response{Body: http.NoBody}
	out := resp
	return out
}

func callerOfNopViaAlias() int {
	return nopViaAliasStatus(nopViaAlias())
}

func nopViaAliasStatus(_ any) int {
	resp := nopViaAlias()
	return resp.StatusCode
}

func nopOfParameter(resp *http.Response) *http.Response {
	resp.Body.Close()
	resp.Body = http.NoBody
	return resp
}

func callerOfNopOfParameter(r *http.Response) int {
	resp := nopOfParameter(r)
	return resp.StatusCode
}
