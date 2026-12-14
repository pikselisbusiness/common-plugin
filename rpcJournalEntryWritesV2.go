package shared

import (
	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

// Manual journal entry writes of plugin API v2, matching the external API.
// Served only by hosts that expose v2 (v2.VersionedAPI); others answer
// v2.ErrUnsupported.

type CreateJournalEntryV2Request struct {
	Context RequestContext
	Request v2.JournalEntryRequest
}
type CreateJournalEntryV2Response struct {
	JournalEntryId uint
	Error          error
}

func (m *apiRPCServer) CreateJournalEntryV2(req CreateJournalEntryV2Request, resp *CreateJournalEntryV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	journalEntryId, err := impl.V2().JournalEntries().CreateJournalEntry(req.Context, req.Request)
	resp.JournalEntryId = journalEntryId
	resp.Error = encodableError(err)
	return nil
}

func (a rpcJournalEntriesV2API) CreateJournalEntry(context RequestContext, request v2.JournalEntryRequest) (uint, error) {
	var reply CreateJournalEntryV2Response
	if err := a.api.client.Call("Plugin.CreateJournalEntryV2", CreateJournalEntryV2Request{Context: context, Request: request}, &reply); err != nil {
		return 0, err
	}
	return reply.JournalEntryId, reply.Error
}

type UpdateJournalEntryV2Request struct {
	Context        RequestContext
	JournalEntryId uint
	Request        v2.JournalEntryRequest
}
type UpdateJournalEntryV2Response struct {
	Error error
}

func (m *apiRPCServer) UpdateJournalEntryV2(req UpdateJournalEntryV2Request, resp *UpdateJournalEntryV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	resp.Error = encodableError(impl.V2().JournalEntries().UpdateJournalEntry(req.Context, req.JournalEntryId, req.Request))
	return nil
}

func (a rpcJournalEntriesV2API) UpdateJournalEntry(context RequestContext, journalEntryId uint, request v2.JournalEntryRequest) error {
	var reply UpdateJournalEntryV2Response
	if err := a.api.client.Call("Plugin.UpdateJournalEntryV2", UpdateJournalEntryV2Request{Context: context, JournalEntryId: journalEntryId, Request: request}, &reply); err != nil {
		return err
	}
	return reply.Error
}

type DeleteJournalEntryV2Request struct {
	Context        RequestContext
	JournalEntryId uint
}
type DeleteJournalEntryV2Response struct {
	Error error
}

func (m *apiRPCServer) DeleteJournalEntryV2(req DeleteJournalEntryV2Request, resp *DeleteJournalEntryV2Response) error {
	impl, ok := m.impl.(v2.VersionedAPI)
	if !ok {
		resp.Error = encodableError(v2.ErrUnsupported)
		return nil
	}
	resp.Error = encodableError(impl.V2().JournalEntries().DeleteJournalEntry(req.Context, req.JournalEntryId))
	return nil
}

func (a rpcJournalEntriesV2API) DeleteJournalEntry(context RequestContext, journalEntryId uint) error {
	var reply DeleteJournalEntryV2Response
	if err := a.api.client.Call("Plugin.DeleteJournalEntryV2", DeleteJournalEntryV2Request{Context: context, JournalEntryId: journalEntryId}, &reply); err != nil {
		return err
	}
	return reply.Error
}
