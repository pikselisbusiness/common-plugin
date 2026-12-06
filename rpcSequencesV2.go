package shared

import (
	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// Sequences of plugin API v2. Served by hosts that implement sequenceHost;
// others answer v2.ErrUnsupported.

// sequenceHost is the host side of v2.SequencesAPI, found by method name so a
// host built against an older SDK tag can already serve it.
type sequenceHost interface {
	NextPluginSequenceId(context RequestContext, table string, column string) (int64, error)
}

type NextSequenceIdV2Request struct {
	Context RequestContext
	Table   string
	Column  string
}
type NextSequenceIdV2Response struct {
	NextId int64
	Error  error
}

func (m *apiRPCServer) NextSequenceIdV2(req NextSequenceIdV2Request, resp *NextSequenceIdV2Response) error {
	host, ok := m.impl.(sequenceHost)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	nextId, err := host.NextPluginSequenceId(req.Context, req.Table, req.Column)
	resp.NextId = nextId
	resp.Error = encodableError(err)
	return nil
}

type rpcSequencesV2API struct {
	api *apiRPCClient
}

func (a rpcSequencesV2API) NextId(context RequestContext, table string, column string) (int64, error) {
	var reply NextSequenceIdV2Response
	if err := a.api.client.Call("Plugin.NextSequenceIdV2", NextSequenceIdV2Request{Context: context, Table: table, Column: column}, &reply); err != nil {
		return 0, err
	}
	return reply.NextId, reply.Error
}
