package shared

import (
	"net/rpc"

	"github.com/pikselisbusiness/go-plugin"
)

type apiRPCClient struct {
	client *rpc.Client
	broker *plugin.MuxBroker
}

type apiRPCServer struct {
	impl   API
	broker *plugin.MuxBroker
}

//RegisterCronJob

type RegisterCronJobRequest struct {
	Schedule string
}
type RegisterCronJobResponse struct {
}

//RegisterCronJobWithTag

type RegisterCronJobWithTagRequest struct {
	Tag      string
	Schedule string
}
type RegisterCronJobWithTagResponse struct {
}

//ShouldStop

type ShouldStopRequest struct {
}
type ShouldStopResponse struct {
	Stop  bool
	Error error
}

//LogEvent

type LogEventRequest struct {
	Entry []byte
}
type LogEventResponse struct {
	Error error
}

//GetConfigVariable

type GetConfigVariableRequest struct {
	VariableName string
}
type GetConfigVariableResponse struct {
	VariableData string
	Error        error
}

//GetUserInfoForUserId

type GetUserInfoForUserIdRequest struct {
	UserId uint
}
type GetUserInfoForUserIdResponse struct {
	UserInfo UserInfo
}

// GetInvoices
type GetInvoicesRequest struct {
	Request InvoicesRequest
}
type GetInvoicesResponse struct {
	Response InvoicesListResponse
	Error    error
}

// GetDocumentOperations
type GetDocumentOperationsRequest struct {
	Context RequestContext
	Request DocumentOperationsRequest
}
type GetDocumentOperationsResponse struct {
	Response DocumentOperationsResponse
	Error    error
}

// GetInvoiceProducts
type GetInvoiceProductsRequest struct {
	Context   RequestContext
	InvoiceId uint
}
type GetInvoiceProductsResponse struct {
	Products []InvoiceProduct
	Error    error
}

// GetInvoiceReferences
type GetInvoiceReferencesRequest struct {
	Context   RequestContext
	InvoiceId uint
}
type GetInvoiceReferencesResponse struct {
	References []InvoiceReference
	Error      error
}

// GetDivisions
type GetDivisionsRequest struct {
	Context RequestContext
	Request DivisionsRequest
}
type GetDivisionsResponse struct {
	Divisions []Division
	Error     error
}

// GetCompanyById
type GetCompanyByIdRequest struct {
	Context   RequestContext
	CompanyId uint
}
type GetCompanyByIdResponse struct {
	Company Company
	Error   error
}

// GetCompanies
type GetCompaniesRequest struct {
	Context RequestContext
	Request CompaniesRequest
}
type GetCompaniesResponse struct {
	Response CompaniesResponse
	Error    error
}

// GetCompanyByCode
type GetCompanyByCodeRequest struct {
	Context     RequestContext
	CompanyCode string
}
type GetCompanyByCodeResponse struct {
	Company Company
	Error   error
}

// GetCompanyByVatCode
type GetCompanyByVatCodeRequest struct {
	Context        RequestContext
	CompanyVatCode string
}
type GetCompanyByVatCodeResponse struct {
	Company Company
	Error   error
}

// CreateCompany
type CreateCompanyRequest struct {
	Context RequestContext
	Company Company
}
type CreateCompanyResponse struct {
	CompanyId uint
	Error     error
}

// GetCommerceChannelByUUID
type GetCommerceChannelByUUIDRequest struct {
	Context     RequestContext
	ChannelUUID string
}
type GetCommerceChannelByUUIDResponse struct {
	Channel CommerceChannel
	Error   error
}

// CreateCommerceChannel
type CreateCommerceChannelRequest struct {
	Context RequestContext
	Channel CommerceChannel
}
type CreateCommerceChannelResponse struct {
	ChannelID uint
	Error     error
}

// GetCompaniesMap
type GetCompaniesMapRequest struct {
	Context    RequestContext
	CompanyIds []uint
}
type GetCompaniesMapResponse struct {
	Companies map[uint]Company
	Error     error
}

// GetProducts
type GetProductsRequest struct {
	Context RequestContext
	Request ProductsRequest
}
type GetProductsResponse struct {
	Response ProductsResponse
	Error    error
}

// GetProductsMap
type GetProductsMapRequest struct {
	Context    RequestContext
	ProductIds []uint
}
type GetProductsMapResponse struct {
	Products map[uint]Product
	Error    error
}

// GetProducts
type GetProductCategoriesRequest struct {
	Context RequestContext
	Request ProductCategoriesRequest
}
type GetProductCategoriesResponse struct {
	Response ProductCategoriesResponse
	Error    error
}

// GetProductById
type GetProductByIdRequest struct {
	RequestContext RequestContext
	ProductId      uint
}
type GetProductByIdResponse struct {
	Product Product
	Error   error
}

// GetProductByAnyField
type GetProductByAnyFieldRequest struct {
	RequestContext RequestContext
	FieldName      string
	FieldValue     any
}
type GetProductByAnyFieldResponse struct {
	Product Product
	Error   error
}

// GetProductStocks
type GetProductStocksRequest struct {
	RequestContext RequestContext
	Request        ProductStocksRequest
}
type GetProductStocksResponse struct {
	Response ProductStocksResponse
	Error    error
}

// GetAvailableProductQuantityByWarehouses
type GetAvailableProductQuantityByWarehousesRequest struct {
	RequestContext RequestContext
	ProductId      uint
	Warehouses     []string
}
type GetAvailableProductQuantityByWarehousesResponse struct {
	Quantity float64
	Error    error
}

// CreateProduct
type CreateProductRequest struct {
	RequestContext RequestContext
	Request        ProductCreateEditRequest
}
type CreateProductResponse struct {
	ProductId uint
	Error     error
}

// GetOrderById
type GetOrderByIdRequest struct {
	RequestContext RequestContext
	OrderId        uint
}
type GetOrderByIdResponse struct {
	Order Order
	Error error
}

// GetOrders
type GetOrdersRequest struct {
	Context RequestContext
	Request OrdersRequest
}
type GetOrdersResponse struct {
	OrdersResponse OrdersResponse
	Error          error
}

// GetOrders
type GetOrderStatusesRequest struct {
	Context RequestContext
	Request OrderStatusesRequest
}
type GetOrderStatusesResponse struct {
	OrderStatusesResponse OrderStatusesResponse
	Error                 error
}

// GetCountryByName
type GetCountryByNameRequest struct {
	Context RequestContext
	Name    string
}
type GetCountryByNameResponse struct {
	Country Country
	Error   error
}

// GetAllCountries
type GetAllCountriesRequest struct {
	Context RequestContext
}
type GetAllCountriesResponse struct {
	Countries []Country
	Error     error
}

// CreateOrder
type CreateOrderRequest struct {
	Context RequestContext
	Request OrderCreateRequest
}
type CreateOrderResponse struct {
	OrderId       uint
	Error         error
	ErrorResponse OrderErrorResponse
}

// CreateInvoice
type CreateInvoiceRequest struct {
	Context RequestContext
	Request InvoiceCreateUpdateRequest
}
type CreateInvoiceResponse struct {
	InvoiceId     uint
	Error         error
	ErrorResponse InvoiceErrorResponse
}

// GetInvoiceExistsByDocument
type GetInvoiceExistsByDocumentRequest struct {
	Context  RequestContext
	Document string
}
type GetInvoiceExistsByDocumentResponse struct {
	Exists bool
	Error  error
}

// GetInvoicePayments
type GetInvoicePaymentsRequest struct {
	Context RequestContext
	Request InvoicePaymentsRequest
}
type GetInvoicePaymentsResponse struct {
	Response InvoicePaymentsResponse
	Error    error
}

// GetJournalEntries
type GetJournalEntriesRequest struct {
	Context RequestContext
	Request JournalEntriesRequest
}
type GetJournalEntriesResponse struct {
	Response JournalEntriesResponse
	Error    error
}

// GetJournalEntryById
type GetJournalEntryByIdRequest struct {
	Context        RequestContext
	JournalEntryId uint
}
type GetJournalEntryByIdResponse struct {
	JournalEntry JournalEntry
	Error        error
}

// PatchUpdateInvoice
type PatchUpdateInvoiceRequest struct {
	Context   RequestContext
	InvoiceId uint
	Request   map[string]interface{}
}
type PatchUpdateInvoiceResponse struct {
	Error error
}

// CreateInvoiceReference
type CreateInvoiceReferenceRequest struct {
	Context RequestContext
	Request InvoiceReference
}
type CreateInvoiceReferenceResponse struct {
	Error error
}

// CreateIntegrationSyncRecord
type CreateIntegrationSyncRecordRequest struct {
	Context    RequestContext
	SyncRecord IntegrationSyncRecord
}
type CreateIntegrationSyncRecordResponse struct {
	SyncRecordId uint
	Error        error
}

// DeleteIntegrationSyncRecordById
type DeleteIntegrationSyncRecordByIdRequest struct {
	Context      RequestContext
	SyncRecordId uint
}
type DeleteIntegrationSyncRecordByIdResponse struct {
	Error error
}

// GetIntegrationSyncRecords
type GetIntegrationSyncRecordsRequest struct {
	Context RequestContext
	Request IntegrationSyncRecordsRequest
}
type GetIntegrationSyncRecordsResponse struct {
	SyncRecords []IntegrationSyncRecord
	Error       error
}

// UpsertPluginSyncState
type UpsertPluginSyncStateRequest struct {
	Context RequestContext
	State   PluginSyncState
}
type UpsertPluginSyncStateResponse struct {
	Error error
}

// ListPluginSyncStates
type ListPluginSyncStatesRequest struct {
	Context RequestContext
	Request PluginSyncStateRequest
}
type ListPluginSyncStatesResponse struct {
	Response PluginSyncStateResponse
	Error    error
}

// CountPluginSyncStates
type CountPluginSyncStatesRequest struct {
	Context RequestContext
	Request PluginSyncStateRequest
}
type CountPluginSyncStatesResponse struct {
	Count int64
	Error error
}

// GetPosDiscountCards
type GetPosDiscountCardsRequest struct {
	Context RequestContext
	Request PosDiscountCardsRequest
}
type GetPosDiscountCardsResponse struct {
	Response PosDiscountCardsResponse
	Error    error
}

// GetCustomFields
type GetCustomFieldsRequest struct {
	Context RequestContext
	Request CustomFieldsRequest
}
type GetCustomFieldsResponse struct {
	Response CustomFieldsResponse
	Error    error
}

// CreateCustomField
type CreateCustomFieldRequest struct {
	Context RequestContext
	Request CustomField
}
type CreateCustomFieldResponse struct {
	FieldId uint
	Error   error
}

// SendEmail
type SendEmailRequest struct {
	Context RequestContext
	Request EmailRequest
}
type SendEmailResponse struct {
	Error error
}

// UploadFile
type UploadFileRequest struct {
	Context RequestContext
	Request FileUploadRequest
}
type UploadFileResponse struct {
	Response FileUploadResponse
	Error    error
}

// DeleteFile
type DeleteFileRequest struct {
	Context  RequestContext
	UploadId uint
}
type DeleteFileResponse struct {
	Error error
}

// GetFile
type GetFileRequest struct {
	Context  RequestContext
	UploadId uint
}
type GetFileResponse struct {
	Response FileDownloadResponse
	Error    error
}

// PatchUpdateOrder
type PatchUpdateOrderRequest struct {
	Context RequestContext
	OrderId uint
	Request map[string]interface{}
}
type PatchUpdateOrderResponse struct {
	Error error
}

func (m *apiRPCServer) RegisterCronJob(req RegisterCronJobRequest, resp *RegisterCronJobResponse) error {
	m.impl.RegisterCronJob(req.Schedule)

	return nil
}
func (m *apiRPCClient) RegisterCronJob(schedule string) {

	var reply RegisterCronJobResponse
	err := m.client.Call("Plugin.RegisterCronJob", RegisterCronJobRequest{
		Schedule: schedule,
	}, &reply)
	if err != nil {
		// return err
	}

	// return nil
}

func (m *apiRPCServer) RegisterCronJobWithTag(req RegisterCronJobWithTagRequest, resp *RegisterCronJobWithTagResponse) error {
	m.impl.RegisterCronJobWithTag(req.Tag, req.Schedule)

	return nil
}
func (m *apiRPCClient) RegisterCronJobWithTag(tag, schedule string) {

	var reply RegisterCronJobWithTagResponse
	err := m.client.Call("Plugin.RegisterCronJobWithTag", RegisterCronJobWithTagRequest{
		Tag:      tag,
		Schedule: schedule,
	}, &reply)
	if err != nil {
		// return err
	}

	// return nil
}

// ShouldStop is served through an assertion rather than a call on API, because
// APIStopper is an optional capability — see its doc comment. A host that does
// not implement it answers "keep going" instead of failing the call.
func (m *apiRPCServer) ShouldStop(req ShouldStopRequest, resp *ShouldStopResponse) error {
	stopper, ok := m.impl.(APIStopper)
	if !ok {
		resp.Stop = false
		return nil
	}

	stop, err := stopper.ShouldStop()

	resp.Stop = stop
	resp.Error = encodableError(err)

	return nil
}

// ShouldStop asks the host whether it has begun shutting down. Poll it between
// chunks of long work — a page of a catalogue sync, a batch of an import —
// persist how far you got, and return.
//
// Polled rather than pushed because this link is net/rpc: a context cannot cross
// it and an in-flight call has no deadline, so the host cannot interrupt work
// already running. One local round-trip per chunk is cheap next to whatever
// remote call the chunk itself makes.
//
// An error means no answer — most likely a host older than this method — and
// must be read as "carry on". Never stop working because the question failed.
func (m *apiRPCClient) ShouldStop() (bool, error) {

	var reply ShouldStopResponse
	err := m.client.Call("Plugin.ShouldStop", ShouldStopRequest{}, &reply)
	if err != nil {
		return false, err
	}

	return reply.Stop, reply.Error
}

// LogEvent is served through an assertion, like ShouldStop: APIEventLogger is
// optional. A host without it answers an error the plugin ignores.
func (m *apiRPCServer) LogEvent(req LogEventRequest, resp *LogEventResponse) error {
	logger, ok := m.impl.(APIEventLogger)
	if !ok {
		resp.Error = encodableError(ErrEventLogUnsupported)
		return nil
	}
	resp.Error = encodableError(logger.LogEvent(req.Entry))
	return nil
}

// LogEvent writes an entry to the host's plugin event log; see shared.LogEvent.
func (m *apiRPCClient) LogEvent(entryJSON []byte) error {
	var reply LogEventResponse
	if err := m.client.Call("Plugin.LogEvent", LogEventRequest{Entry: entryJSON}, &reply); err != nil {
		return err
	}
	return reply.Error
}

func (m *apiRPCServer) GetConfigVariable(req GetConfigVariableRequest, resp *GetConfigVariableResponse) error {
	data, err := m.impl.GetConfigVariable(req.VariableName)

	resp.VariableData = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetConfigVariable(variableName string) (string, error) {

	var reply GetConfigVariableResponse
	err := m.client.Call("Plugin.GetConfigVariable", GetConfigVariableRequest{
		VariableName: variableName,
	}, &reply)
	if err != nil {
		return "", err
	}

	return reply.VariableData, reply.Error
}

func (m *apiRPCServer) GetUserInfoForUserId(req GetUserInfoForUserIdRequest, resp *GetUserInfoForUserIdResponse) error {
	data := m.impl.GetUserInfoForUserId(req.UserId)

	resp.UserInfo = data

	return nil
}
func (m *apiRPCClient) GetUserInfoForUserId(userId uint) UserInfo {

	var reply GetUserInfoForUserIdResponse
	err := m.client.Call("Plugin.GetUserInfoForUserId", GetUserInfoForUserIdRequest{
		UserId: userId,
	}, &reply)
	if err != nil {
		return UserInfo{}
	}

	return reply.UserInfo
}

func (m *apiRPCServer) GetInvoices(req GetInvoicesRequest, resp *GetInvoicesResponse) error {
	data, err := m.impl.GetInvoices(req.Request)

	resp.Response = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetInvoices(request InvoicesRequest) (InvoicesListResponse, error) {

	var reply GetInvoicesResponse
	err := m.client.Call("Plugin.GetInvoices", GetInvoicesRequest{
		Request: request,
	}, &reply)
	if err != nil {
		return InvoicesListResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) GetDocumentOperations(req GetDocumentOperationsRequest, resp *GetDocumentOperationsResponse) error {
	data, err := m.impl.GetDocumentOperations(req.Context, req.Request)

	resp.Response = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetDocumentOperations(context RequestContext, request DocumentOperationsRequest) (DocumentOperationsResponse, error) {

	var reply GetDocumentOperationsResponse
	err := m.client.Call("Plugin.GetDocumentOperations", GetDocumentOperationsRequest{
		Request: request,
	}, &reply)
	if err != nil {
		return DocumentOperationsResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) GetInvoiceProducts(req GetInvoiceProductsRequest, resp *GetInvoiceProductsResponse) error {
	data, err := m.impl.GetInvoiceProducts(req.Context, req.InvoiceId)

	resp.Products = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetInvoiceProducts(context RequestContext, invoiceId uint) ([]InvoiceProduct, error) {

	var reply GetInvoiceProductsResponse
	err := m.client.Call("Plugin.GetInvoiceProducts", GetInvoiceProductsRequest{
		Context:   context,
		InvoiceId: invoiceId,
	}, &reply)
	if err != nil {
		return []InvoiceProduct{}, err
	}

	return reply.Products, reply.Error
}

func (m *apiRPCServer) GetInvoiceReferences(req GetInvoiceReferencesRequest, resp *GetInvoiceReferencesResponse) error {
	data, err := m.impl.GetInvoiceReferences(req.Context, req.InvoiceId)

	resp.References = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetInvoiceReferences(context RequestContext, invoiceId uint) ([]InvoiceReference, error) {

	var reply GetInvoiceReferencesResponse
	err := m.client.Call("Plugin.GetInvoiceReferences", GetInvoiceReferencesRequest{
		Context:   context,
		InvoiceId: invoiceId,
	}, &reply)
	if err != nil {
		return []InvoiceReference{}, err
	}

	return reply.References, reply.Error
}

func (m *apiRPCServer) GetDivisions(req GetDivisionsRequest, resp *GetDivisionsResponse) error {
	data, err := m.impl.GetDivisions(req.Context, req.Request)

	resp.Divisions = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetDivisions(context RequestContext, request DivisionsRequest) ([]Division, error) {

	var reply GetDivisionsResponse
	err := m.client.Call("Plugin.GetDivisions", GetDivisionsRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return []Division{}, err
	}

	return reply.Divisions, reply.Error
}

func (m *apiRPCServer) GetCompanyById(req GetCompanyByIdRequest, resp *GetCompanyByIdResponse) error {
	company, err := m.impl.GetCompanyById(req.Context, req.CompanyId)

	resp.Company = company
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetCompanyById(context RequestContext, companyId uint) (Company, error) {

	var reply GetCompanyByIdResponse
	err := m.client.Call("Plugin.GetCompanyById", GetCompanyByIdRequest{
		Context:   context,
		CompanyId: companyId,
	}, &reply)
	if err != nil {
		return Company{}, err
	}

	return reply.Company, reply.Error
}

func (m *apiRPCServer) GetCompanies(req GetCompaniesRequest, resp *GetCompaniesResponse) error {
	response, err := m.impl.GetCompanies(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetCompanies(context RequestContext, request CompaniesRequest) (CompaniesResponse, error) {

	var reply GetCompaniesResponse
	err := m.client.Call("Plugin.GetCompanies", GetCompaniesRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return CompaniesResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) GetCompanyByCode(req GetCompanyByCodeRequest, resp *GetCompanyByCodeResponse) error {
	company, err := m.impl.GetCompanyByCode(req.Context, req.CompanyCode)

	resp.Company = company
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetCompanyByCode(context RequestContext, companyCode string) (Company, error) {

	var reply GetCompanyByCodeResponse
	err := m.client.Call("Plugin.GetCompanyByCode", GetCompanyByCodeRequest{
		Context:     context,
		CompanyCode: companyCode,
	}, &reply)
	if err != nil {
		return Company{}, err
	}

	return reply.Company, reply.Error
}

func (m *apiRPCServer) GetCompanyByVatCode(req GetCompanyByVatCodeRequest, resp *GetCompanyByVatCodeResponse) error {
	company, err := m.impl.GetCompanyByVatCode(req.Context, req.CompanyVatCode)

	resp.Company = company
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetCompanyByVatCode(context RequestContext, companyVatCode string) (Company, error) {

	var reply GetCompanyByVatCodeResponse
	err := m.client.Call("Plugin.GetCompanyByVatCode", GetCompanyByVatCodeRequest{
		Context:        context,
		CompanyVatCode: companyVatCode,
	}, &reply)
	if err != nil {
		return Company{}, err
	}

	return reply.Company, reply.Error
}

func (m *apiRPCServer) CreateCompany(req CreateCompanyRequest, resp *CreateCompanyResponse) error {
	companyId, err := m.impl.CreateCompany(req.Context, req.Company)

	resp.CompanyId = companyId
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) CreateCompany(context RequestContext, company Company) (uint, error) {

	var reply CreateCompanyResponse
	err := m.client.Call("Plugin.CreateCompany", CreateCompanyRequest{
		Context: context,
		Company: company,
	}, &reply)
	if err != nil {
		return 0, err
	}

	return reply.CompanyId, reply.Error
}

func (m *apiRPCServer) GetCommerceChannelByUUID(req GetCommerceChannelByUUIDRequest, resp *GetCommerceChannelByUUIDResponse) error {
	channel, err := m.impl.GetCommerceChannelByUUID(req.Context, req.ChannelUUID)

	resp.Channel = channel
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetCommerceChannelByUUID(context RequestContext, channelUUID string) (CommerceChannel, error) {

	var reply GetCommerceChannelByUUIDResponse
	err := m.client.Call("Plugin.GetCommerceChannelByUUID", GetCommerceChannelByUUIDRequest{
		Context:     context,
		ChannelUUID: channelUUID,
	}, &reply)
	if err != nil {
		return CommerceChannel{}, err
	}

	return reply.Channel, reply.Error
}

func (m *apiRPCServer) CreateCommerceChannel(req CreateCommerceChannelRequest, resp *CreateCommerceChannelResponse) error {
	channelId, err := m.impl.CreateCommerceChannel(req.Context, req.Channel)

	resp.ChannelID = channelId
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) CreateCommerceChannel(context RequestContext, channel CommerceChannel) (uint, error) {

	var reply CreateCommerceChannelResponse
	err := m.client.Call("Plugin.CreateCommerceChannel", CreateCommerceChannelRequest{
		Context: context,
		Channel: channel,
	}, &reply)
	if err != nil {
		return 0, err
	}

	return reply.ChannelID, reply.Error
}

func (m *apiRPCServer) GetCompaniesMap(req GetCompaniesMapRequest, resp *GetCompaniesMapResponse) error {
	companies, err := m.impl.GetCompaniesMap(req.Context, req.CompanyIds)

	resp.Companies = companies
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetCompaniesMap(context RequestContext, companyIds []uint) (map[uint]Company, error) {

	var reply GetCompaniesMapResponse
	err := m.client.Call("Plugin.GetCompaniesMap", GetCompaniesMapRequest{
		Context:    context,
		CompanyIds: companyIds,
	}, &reply)
	if err != nil {
		return map[uint]Company{}, err
	}

	return reply.Companies, reply.Error
}
func (m *apiRPCServer) GetProducts(req GetProductsRequest, resp *GetProductsResponse) error {
	response, err := m.impl.GetProducts(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetProducts(context RequestContext, request ProductsRequest) (ProductsResponse, error) {

	var reply GetProductsResponse
	err := m.client.Call("Plugin.GetProducts", GetProductsRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return ProductsResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) GetProductsMap(req GetProductsMapRequest, resp *GetProductsMapResponse) error {
	products, err := m.impl.GetProductsMap(req.Context, req.ProductIds)

	resp.Products = products
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetProductsMap(context RequestContext, productIds []uint) (map[uint]Product, error) {

	var reply GetProductsMapResponse
	err := m.client.Call("Plugin.GetProductsMap", GetProductsMapRequest{
		Context:    context,
		ProductIds: productIds,
	}, &reply)
	if err != nil {
		return map[uint]Product{}, err
	}

	return reply.Products, reply.Error
}

func (m *apiRPCServer) GetProductById(req GetProductByIdRequest, resp *GetProductByIdResponse) error {
	product, err := m.impl.GetProductById(req.RequestContext, req.ProductId)
	resp.Product = product
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetProductById(rc RequestContext, productId uint) (Product, error) {

	var reply GetProductByIdResponse
	err := m.client.Call("Plugin.GetProductById", GetProductByIdRequest{
		RequestContext: rc,
		ProductId:      productId,
	}, &reply)
	if err != nil {
		return Product{}, err
	}

	return reply.Product, reply.Error
}

func (m *apiRPCServer) GetProductByAnyField(req GetProductByAnyFieldRequest, resp *GetProductByAnyFieldResponse) error {
	product, err := m.impl.GetProductByAnyField(req.RequestContext, req.FieldName, req.FieldValue)
	resp.Product = product
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetProductByAnyField(rc RequestContext, fieldName string, fieldValue any) (Product, error) {

	var reply GetProductByAnyFieldResponse
	err := m.client.Call("Plugin.GetProductByAnyField", GetProductByAnyFieldRequest{
		RequestContext: rc,
		FieldName:      fieldName,
		FieldValue:     fieldValue,
	}, &reply)
	if err != nil {
		return Product{}, err
	}

	return reply.Product, reply.Error
}

func (m *apiRPCServer) GetProductStocks(req GetProductStocksRequest, resp *GetProductStocksResponse) error {
	response, err := m.impl.GetProductStocks(req.RequestContext, req.Request)
	resp.Response = response
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetProductStocks(rc RequestContext, request ProductStocksRequest) (ProductStocksResponse, error) {

	var reply GetProductStocksResponse
	err := m.client.Call("Plugin.GetProductStocks", GetProductStocksRequest{
		RequestContext: rc,
		Request:        request,
	}, &reply)
	if err != nil {
		return ProductStocksResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) GetAvailableProductQuantityByWarehouses(req GetAvailableProductQuantityByWarehousesRequest, resp *GetAvailableProductQuantityByWarehousesResponse) error {
	quantity, err := m.impl.GetAvailableProductQuantityByWarehouses(req.RequestContext, req.ProductId, req.Warehouses)
	resp.Quantity = quantity
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetAvailableProductQuantityByWarehouses(rc RequestContext, productId uint, warehouses []string) (float64, error) {

	var reply GetAvailableProductQuantityByWarehousesResponse
	err := m.client.Call("Plugin.GetAvailableProductQuantityByWarehouses", GetAvailableProductQuantityByWarehousesRequest{
		RequestContext: rc,
		ProductId:      productId,
		Warehouses:     warehouses,
	}, &reply)
	if err != nil {
		return 0, err
	}

	return reply.Quantity, reply.Error
}
func (m *apiRPCServer) CreateProduct(req CreateProductRequest, resp *CreateProductResponse) error {
	productId, err := m.impl.CreateProduct(req.RequestContext, req.Request)
	resp.ProductId = productId
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) CreateProduct(rc RequestContext, request ProductCreateEditRequest) (uint, error) {

	var reply CreateProductResponse
	err := m.client.Call("Plugin.CreateProduct", CreateProductRequest{
		RequestContext: rc,
		Request:        request,
	}, &reply)
	if err != nil {
		return 0, err
	}

	return reply.ProductId, reply.Error
}

func (m *apiRPCServer) GetProductCategories(req GetProductCategoriesRequest, resp *GetProductCategoriesResponse) error {
	response, err := m.impl.GetProductCategories(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetProductCategories(context RequestContext, request ProductCategoriesRequest) (ProductCategoriesResponse, error) {

	var reply GetProductCategoriesResponse
	err := m.client.Call("Plugin.GetProductCategories", GetProductCategoriesRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return ProductCategoriesResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) GetOrderById(req GetOrderByIdRequest, resp *GetOrderByIdResponse) error {
	order, err := m.impl.GetOrderById(req.RequestContext, req.OrderId)
	resp.Order = order
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetOrderById(rc RequestContext, orderId uint) (Order, error) {

	var reply GetOrderByIdResponse
	err := m.client.Call("Plugin.GetOrderById", GetOrderByIdRequest{
		RequestContext: rc,
		OrderId:        orderId,
	}, &reply)
	if err != nil {
		return Order{}, err
	}

	return reply.Order, reply.Error
}

func (m *apiRPCServer) GetOrders(req GetOrdersRequest, resp *GetOrdersResponse) error {
	data, err := m.impl.GetOrders(req.Context, req.Request)

	resp.OrdersResponse = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetOrders(context RequestContext, request OrdersRequest) (OrdersResponse, error) {

	var reply GetOrdersResponse
	err := m.client.Call("Plugin.GetOrders", GetOrdersRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return OrdersResponse{}, err
	}

	return reply.OrdersResponse, reply.Error
}

func (m *apiRPCServer) GetOrderStatuses(req GetOrderStatusesRequest, resp *GetOrderStatusesResponse) error {
	data, err := m.impl.GetOrderStatuses(req.Context, req.Request)

	resp.OrderStatusesResponse = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetOrderStatuses(context RequestContext, request OrderStatusesRequest) (OrderStatusesResponse, error) {

	var reply GetOrderStatusesResponse
	err := m.client.Call("Plugin.GetOrderStatuses", GetOrderStatusesRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return OrderStatusesResponse{}, err
	}

	return reply.OrderStatusesResponse, reply.Error
}

func (m *apiRPCServer) CreateOrder(req CreateOrderRequest, resp *CreateOrderResponse) error {
	orderId, err, errResponse := m.impl.CreateOrder(req.Context, req.Request)

	resp.OrderId = orderId
	resp.Error = encodableError(err)
	resp.ErrorResponse = errResponse

	return nil
}
func (m *apiRPCClient) CreateOrder(context RequestContext, request OrderCreateRequest) (uint, error, OrderErrorResponse) {

	var reply CreateOrderResponse
	err := m.client.Call("Plugin.CreateOrder", CreateOrderRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return 0, err, OrderErrorResponse{}
	}

	return reply.OrderId, reply.Error, reply.ErrorResponse
}

func (m *apiRPCServer) GetCountryByName(req GetCountryByNameRequest, resp *GetCountryByNameResponse) error {
	data, err := m.impl.GetCountryByName(req.Context, req.Name)

	resp.Country = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetCountryByName(context RequestContext, name string) (Country, error) {

	var reply GetCountryByNameResponse
	err := m.client.Call("Plugin.GetCountryByName", GetCountryByNameRequest{
		Context: context,
		Name:    name,
	}, &reply)
	if err != nil {
		return Country{}, err
	}

	return reply.Country, reply.Error
}

func (m *apiRPCServer) GetAllCountries(req GetAllCountriesRequest, resp *GetAllCountriesResponse) error {
	data, err := m.impl.GetAllCountries(req.Context)

	resp.Countries = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetAllCountries(context RequestContext) ([]Country, error) {

	var reply GetAllCountriesResponse
	err := m.client.Call("Plugin.GetAllCountries", GetAllCountriesRequest{
		Context: context,
	}, &reply)
	if err != nil {
		return []Country{}, err
	}

	return reply.Countries, reply.Error
}

func (m *apiRPCServer) CreateInvoice(req CreateInvoiceRequest, resp *CreateInvoiceResponse) error {
	invoiceId, error, errorResponse := m.impl.CreateInvoice(req.Context, req.Request)

	resp.InvoiceId = invoiceId
	resp.Error = encodableError(error)
	resp.ErrorResponse = errorResponse
	return nil
}
func (m *apiRPCClient) CreateInvoice(context RequestContext, request InvoiceCreateUpdateRequest) (uint, error, InvoiceErrorResponse) {

	var reply CreateInvoiceResponse
	err := m.client.Call("Plugin.CreateInvoice", CreateInvoiceRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return 0, err, InvoiceErrorResponse{}
	}

	return reply.InvoiceId, reply.Error, reply.ErrorResponse
}
func (m *apiRPCServer) GetInvoiceExistsByDocument(req GetInvoiceExistsByDocumentRequest, resp *GetInvoiceExistsByDocumentResponse) error {
	exists, error := m.impl.GetInvoiceExistsByDocument(req.Context, req.Document)

	resp.Exists = exists
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) GetInvoiceExistsByDocument(context RequestContext, document string) (bool, error) {

	var reply GetInvoiceExistsByDocumentResponse
	err := m.client.Call("Plugin.GetInvoiceExistsByDocument", GetInvoiceExistsByDocumentRequest{
		Context:  context,
		Document: document,
	}, &reply)
	if err != nil {
		return false, err
	}

	return reply.Exists, reply.Error
}
func (m *apiRPCServer) GetInvoicePayments(req GetInvoicePaymentsRequest, resp *GetInvoicePaymentsResponse) error {
	response, error := m.impl.GetInvoicePayments(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) GetInvoicePayments(context RequestContext, request InvoicePaymentsRequest) (InvoicePaymentsResponse, error) {

	var reply GetInvoicePaymentsResponse
	err := m.client.Call("Plugin.GetInvoicePayments", GetInvoicePaymentsRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return InvoicePaymentsResponse{}, err
	}

	return reply.Response, reply.Error
}
func (m *apiRPCServer) GetJournalEntries(req GetJournalEntriesRequest, resp *GetJournalEntriesResponse) error {
	response, error := m.impl.GetJournalEntries(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) GetJournalEntries(context RequestContext, request JournalEntriesRequest) (JournalEntriesResponse, error) {

	var reply GetJournalEntriesResponse
	err := m.client.Call("Plugin.GetJournalEntries", GetJournalEntriesRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return JournalEntriesResponse{}, err
	}

	return reply.Response, reply.Error
}
func (m *apiRPCServer) GetJournalEntryById(req GetJournalEntryByIdRequest, resp *GetJournalEntryByIdResponse) error {
	journalEntry, error := m.impl.GetJournalEntryById(req.Context, req.JournalEntryId)

	resp.JournalEntry = journalEntry
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) GetJournalEntryById(context RequestContext, journalEntryId uint) (JournalEntry, error) {

	var reply GetJournalEntryByIdResponse
	err := m.client.Call("Plugin.GetJournalEntryById", GetJournalEntryByIdRequest{
		Context:        context,
		JournalEntryId: journalEntryId,
	}, &reply)
	if err != nil {
		return JournalEntry{}, err
	}

	return reply.JournalEntry, reply.Error
}
func (m *apiRPCServer) PatchUpdateInvoice(req PatchUpdateInvoiceRequest, resp *PatchUpdateInvoiceResponse) error {
	error := m.impl.PatchUpdateInvoice(req.Context, req.InvoiceId, req.Request)

	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) PatchUpdateInvoice(context RequestContext, invoiceId uint, request map[string]interface{}) error {

	var reply PatchUpdateInvoiceResponse
	err := m.client.Call("Plugin.PatchUpdateInvoice", PatchUpdateInvoiceRequest{
		Context:   context,
		InvoiceId: invoiceId,
		Request:   request,
	}, &reply)
	if err != nil {
		return err
	}

	return reply.Error
}

func (m *apiRPCServer) CreateInvoiceReference(req CreateInvoiceReferenceRequest, resp *CreateInvoiceReferenceResponse) error {
	error := m.impl.CreateInvoiceReference(req.Context, req.Request)

	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) CreateInvoiceReference(context RequestContext, request InvoiceReference) error {

	var reply CreateInvoiceReferenceResponse
	err := m.client.Call("Plugin.CreateInvoiceReference", CreateInvoiceReferenceRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return err
	}

	return reply.Error
}

func (m *apiRPCServer) CreateIntegrationSyncRecord(req CreateIntegrationSyncRecordRequest, resp *CreateIntegrationSyncRecordResponse) error {
	recordId, error := m.impl.CreateIntegrationSyncRecord(req.Context, req.SyncRecord)

	resp.SyncRecordId = recordId
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) CreateIntegrationSyncRecord(context RequestContext, syncRecord IntegrationSyncRecord) (uint, error) {

	var reply CreateIntegrationSyncRecordResponse
	err := m.client.Call("Plugin.CreateIntegrationSyncRecord", CreateIntegrationSyncRecordRequest{
		Context:    context,
		SyncRecord: syncRecord,
	}, &reply)
	if err != nil {
		return 0, err
	}

	return reply.SyncRecordId, reply.Error
}

func (m *apiRPCServer) DeleteIntegrationSyncRecordById(req DeleteIntegrationSyncRecordByIdRequest, resp *DeleteIntegrationSyncRecordByIdResponse) error {
	error := m.impl.DeleteIntegrationSyncRecordById(req.Context, req.SyncRecordId)

	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) DeleteIntegrationSyncRecordById(context RequestContext, syncRecordId uint) error {

	var reply DeleteIntegrationSyncRecordByIdResponse
	err := m.client.Call("Plugin.DeleteIntegrationSyncRecordById", DeleteIntegrationSyncRecordByIdRequest{
		Context:      context,
		SyncRecordId: syncRecordId,
	}, &reply)
	if err != nil {
		return err
	}

	return reply.Error
}

func (m *apiRPCServer) GetIntegrationSyncRecords(req GetIntegrationSyncRecordsRequest, resp *GetIntegrationSyncRecordsResponse) error {
	records, error := m.impl.GetIntegrationSyncRecords(req.Context, req.Request)

	resp.SyncRecords = records
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) GetIntegrationSyncRecords(context RequestContext, request IntegrationSyncRecordsRequest) ([]IntegrationSyncRecord, error) {

	var reply GetIntegrationSyncRecordsResponse
	err := m.client.Call("Plugin.GetIntegrationSyncRecords", GetIntegrationSyncRecordsRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return []IntegrationSyncRecord{}, err
	}

	return reply.SyncRecords, reply.Error
}

func (m *apiRPCServer) UpsertPluginSyncState(req UpsertPluginSyncStateRequest, resp *UpsertPluginSyncStateResponse) error {
	error := m.impl.UpsertPluginSyncState(req.Context, req.State)

	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) UpsertPluginSyncState(context RequestContext, state PluginSyncState) error {

	var reply UpsertPluginSyncStateResponse
	err := m.client.Call("Plugin.UpsertPluginSyncState", UpsertPluginSyncStateRequest{
		Context: context,
		State:   state,
	}, &reply)
	if err != nil {
		return err
	}

	return reply.Error
}

func (m *apiRPCServer) ListPluginSyncStates(req ListPluginSyncStatesRequest, resp *ListPluginSyncStatesResponse) error {
	response, error := m.impl.ListPluginSyncStates(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) ListPluginSyncStates(context RequestContext, request PluginSyncStateRequest) (PluginSyncStateResponse, error) {

	var reply ListPluginSyncStatesResponse
	err := m.client.Call("Plugin.ListPluginSyncStates", ListPluginSyncStatesRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return PluginSyncStateResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) CountPluginSyncStates(req CountPluginSyncStatesRequest, resp *CountPluginSyncStatesResponse) error {
	count, error := m.impl.CountPluginSyncStates(req.Context, req.Request)

	resp.Count = count
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) CountPluginSyncStates(context RequestContext, request PluginSyncStateRequest) (int64, error) {

	var reply CountPluginSyncStatesResponse
	err := m.client.Call("Plugin.CountPluginSyncStates", CountPluginSyncStatesRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return 0, err
	}

	return reply.Count, reply.Error
}

func (m *apiRPCServer) GetPosDiscountCards(req GetPosDiscountCardsRequest, resp *GetPosDiscountCardsResponse) error {
	response, error := m.impl.GetPosDiscountCards(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) GetPosDiscountCards(context RequestContext, request PosDiscountCardsRequest) (PosDiscountCardsResponse, error) {

	var reply GetPosDiscountCardsResponse
	err := m.client.Call("Plugin.GetPosDiscountCards", GetPosDiscountCardsRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return PosDiscountCardsResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) GetCustomFields(req GetCustomFieldsRequest, resp *GetCustomFieldsResponse) error {
	response, error := m.impl.GetCustomFields(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) GetCustomFields(context RequestContext, request CustomFieldsRequest) (CustomFieldsResponse, error) {

	var reply GetCustomFieldsResponse
	err := m.client.Call("Plugin.GetCustomFields", GetCustomFieldsRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return CustomFieldsResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) CreateCustomField(req CreateCustomFieldRequest, resp *CreateCustomFieldResponse) error {
	fieldId, error := m.impl.CreateCustomField(req.Context, req.Request)

	resp.FieldId = fieldId
	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) CreateCustomField(context RequestContext, request CustomField) (uint, error) {

	var reply CreateCustomFieldResponse
	err := m.client.Call("Plugin.CreateCustomField", CreateCustomFieldRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return 0, err
	}

	return reply.FieldId, reply.Error
}

func (m *apiRPCServer) SendEmail(req SendEmailRequest, resp *SendEmailResponse) error {
	error := m.impl.SendEmail(req.Context, req.Request)

	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) SendEmail(context RequestContext, request EmailRequest) error {

	var reply SendEmailResponse
	err := m.client.Call("Plugin.SendEmail", SendEmailRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return err
	}

	return reply.Error
}
func (m *apiRPCServer) PatchUpdateOrder(req PatchUpdateOrderRequest, resp *PatchUpdateOrderResponse) error {
	error := m.impl.PatchUpdateOrder(req.Context, req.OrderId, req.Request)

	resp.Error = encodableError(error)
	return nil
}
func (m *apiRPCClient) PatchUpdateOrder(context RequestContext, orderId uint, request map[string]interface{}) error {

	var reply PatchUpdateOrderResponse
	err := m.client.Call("Plugin.PatchUpdateOrder", PatchUpdateOrderRequest{
		Context: context,
		OrderId: orderId,
		Request: request,
	}, &reply)
	if err != nil {
		return err
	}

	return reply.Error
}

func (m *apiRPCServer) UploadFile(req UploadFileRequest, resp *UploadFileResponse) error {
	response, err := m.impl.UploadFile(req.Context, req.Request)

	resp.Response = response
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) UploadFile(context RequestContext, request FileUploadRequest) (FileUploadResponse, error) {

	var reply UploadFileResponse
	err := m.client.Call("Plugin.UploadFile", UploadFileRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return FileUploadResponse{}, err
	}

	return reply.Response, reply.Error
}

func (m *apiRPCServer) DeleteFile(req DeleteFileRequest, resp *DeleteFileResponse) error {
	err := m.impl.DeleteFile(req.Context, req.UploadId)

	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) DeleteFile(context RequestContext, uploadId uint) error {

	var reply DeleteFileResponse
	err := m.client.Call("Plugin.DeleteFile", DeleteFileRequest{
		Context:  context,
		UploadId: uploadId,
	}, &reply)
	if err != nil {
		return err
	}

	return reply.Error
}

func (m *apiRPCServer) GetFile(req GetFileRequest, resp *GetFileResponse) error {
	response, err := m.impl.GetFile(req.Context, req.UploadId)

	resp.Response = response
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) GetFile(context RequestContext, uploadId uint) (FileDownloadResponse, error) {

	var reply GetFileResponse
	err := m.client.Call("Plugin.GetFile", GetFileRequest{
		Context:  context,
		UploadId: uploadId,
	}, &reply)
	if err != nil {
		return FileDownloadResponse{}, err
	}

	return reply.Response, reply.Error
}

// UpsertProductFeature
type UpsertProductFeatureRequest struct {
	Context RequestContext
	Request UpsertFeatureRequest
}
type UpsertProductFeatureResponse struct {
	Response UpsertFeatureResponse
	Error    error
}

func (m *apiRPCServer) UpsertProductFeature(req UpsertProductFeatureRequest, resp *UpsertProductFeatureResponse) error {
	data, err := m.impl.UpsertProductFeature(req.Context, req.Request)

	resp.Response = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) UpsertProductFeature(context RequestContext, request UpsertFeatureRequest) (UpsertFeatureResponse, error) {

	var reply UpsertProductFeatureResponse
	err := m.client.Call("Plugin.UpsertProductFeature", UpsertProductFeatureRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return UpsertFeatureResponse{}, err
	}

	return reply.Response, reply.Error
}

// ReplaceProductFeatures
type ReplaceProductFeaturesRPCRequest struct {
	Context RequestContext
	Request ReplaceProductFeaturesRequest
}
type ReplaceProductFeaturesRPCResponse struct {
	Response ReplaceProductFeaturesResult
	Error    error
}

func (m *apiRPCServer) ReplaceProductFeatures(req ReplaceProductFeaturesRPCRequest, resp *ReplaceProductFeaturesRPCResponse) error {
	data, err := m.impl.ReplaceProductFeatures(req.Context, req.Request)

	resp.Response = data
	resp.Error = encodableError(err)

	return nil
}
func (m *apiRPCClient) ReplaceProductFeatures(context RequestContext, request ReplaceProductFeaturesRequest) (ReplaceProductFeaturesResult, error) {

	var reply ReplaceProductFeaturesRPCResponse
	err := m.client.Call("Plugin.ReplaceProductFeatures", ReplaceProductFeaturesRPCRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return ReplaceProductFeaturesResult{}, err
	}

	return reply.Response, reply.Error
}

// PruneProductFeatures
type PruneProductFeaturesRPCRequest struct {
	Context RequestContext
	Request PruneProductFeaturesRequest
}
type PruneProductFeaturesRPCResponse struct {
	Response PruneProductFeaturesResult
	Error    error
}

func (m *apiRPCServer) PruneProductFeatures(req PruneProductFeaturesRPCRequest, resp *PruneProductFeaturesRPCResponse) error {
	data, err := m.impl.PruneProductFeatures(req.Context, req.Request)
	resp.Response = data
	resp.Error = encodableError(err)
	return nil
}
func (m *apiRPCClient) PruneProductFeatures(context RequestContext, request PruneProductFeaturesRequest) (PruneProductFeaturesResult, error) {
	var reply PruneProductFeaturesRPCResponse
	err := m.client.Call("Plugin.PruneProductFeatures", PruneProductFeaturesRPCRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return PruneProductFeaturesResult{}, err
	}
	return reply.Response, reply.Error
}

// ImportProducts
type ImportProductsRPCRequest struct {
	Context RequestContext
	Request ImportProductsRequest
}
type ImportProductsRPCResponse struct {
	Response ImportProductsResponse
	Error    error
}

func (m *apiRPCServer) ImportProducts(req ImportProductsRPCRequest, resp *ImportProductsRPCResponse) error {
	data, err := m.impl.ImportProducts(req.Context, req.Request)
	resp.Response = data
	resp.Error = encodableError(err)
	return nil
}
func (m *apiRPCClient) ImportProducts(context RequestContext, request ImportProductsRequest) (ImportProductsResponse, error) {
	var reply ImportProductsRPCResponse
	err := m.client.Call("Plugin.ImportProducts", ImportProductsRPCRequest{
		Context: context,
		Request: request,
	}, &reply)
	if err != nil {
		return ImportProductsResponse{}, err
	}
	return reply.Response, reply.Error
}
