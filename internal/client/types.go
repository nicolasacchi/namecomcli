package client

// HelloResponse from GET /core/v1/hello
type HelloResponse struct {
	ServerName string `json:"serverName"`
	Motd       string `json:"motd"`
	Username   string `json:"username"`
	ServerTime string `json:"serverTime"`
}

// Domain represents a registered domain.
type Domain struct {
	DomainName       string    `json:"domainName"`
	Nameservers      []string  `json:"nameservers,omitempty"`
	Contacts         *Contacts `json:"contacts,omitempty"`
	PrivacyEnabled   bool      `json:"privacyEnabled"`
	Locked           bool      `json:"locked"`
	AutorenewEnabled bool      `json:"autorenewEnabled"`
	ExpireDate       string    `json:"expireDate"`
	CreateDate       string    `json:"createDate"`
	RenewalPrice     float64   `json:"renewalPrice,omitempty"`
}

// Contacts holds the four contact roles for a domain.
type Contacts struct {
	Registrant *Contact `json:"registrant,omitempty"`
	Admin      *Contact `json:"admin,omitempty"`
	Tech       *Contact `json:"tech,omitempty"`
	Billing    *Contact `json:"billing,omitempty"`
}

// Contact represents a domain contact.
type Contact struct {
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	CompanyName string `json:"companyName,omitempty"`
	Address1    string `json:"address1"`
	Address2    string `json:"address2,omitempty"`
	City        string `json:"city"`
	State       string `json:"state"`
	Zip         string `json:"zip"`
	Country     string `json:"country"`
	Phone       string `json:"phone"`
	Fax         string `json:"fax,omitempty"`
	Email       string `json:"email"`
}

// Record represents a DNS record.
type Record struct {
	ID         int32  `json:"id,omitempty"`
	DomainName string `json:"domainName,omitempty"`
	Host       string `json:"host"`
	Fqdn       string `json:"fqdn,omitempty"`
	Type       string `json:"type"`
	Answer     string `json:"answer"`
	TTL        uint32 `json:"ttl"`
	Priority   uint32 `json:"priority,omitempty"`
}

// Transfer represents a domain transfer.
type Transfer struct {
	DomainName string `json:"domainName"`
	Email      string `json:"email,omitempty"`
	Status     string `json:"status"`
}

// DNSSEC represents a DNSSEC record.
type DNSSEC struct {
	DomainName string `json:"domainName"`
	KeyTag     int32  `json:"keyTag"`
	Algorithm  int32  `json:"algorithm"`
	DigestType int32  `json:"digestType"`
	Digest     string `json:"digest"`
}

// EmailForwarding represents an email forwarding rule.
type EmailForwarding struct {
	DomainName string `json:"domainName,omitempty"`
	EmailBox   string `json:"emailBox"`
	EmailTo    string `json:"emailTo"`
}

// URLForwarding represents a URL forwarding rule.
type URLForwarding struct {
	DomainName string `json:"domainName,omitempty"`
	Host       string `json:"host"`
	ForwardsTo string `json:"forwardsTo"`
	Type       string `json:"type"`
	Title      string `json:"title,omitempty"`
	Meta       string `json:"meta,omitempty"`
}

// URLForwardingUpdate holds the fields to change. The API leaves a field that is
// not in the request as it is, so nil fields are left out.
type URLForwardingUpdate struct {
	ForwardsTo *string `json:"forwardsTo,omitempty"`
	Type       *string `json:"type,omitempty"`
	Title      *string `json:"title,omitempty"`
	Meta       *string `json:"meta,omitempty"`
}

// VanityNameserver represents a vanity nameserver.
type VanityNameserver struct {
	DomainName string   `json:"domainName"`
	Hostname   string   `json:"hostname"`
	IPs        []string `json:"ips,omitempty"`
}

// Webhook represents a webhook subscription.
type Webhook struct {
	ID        int32    `json:"id,omitempty"`
	URL       string   `json:"url"`
	EventType []string `json:"event_types,omitempty"`
}

// WebhookUpdate holds the fields to change; empty ones are left out.
type WebhookUpdate struct {
	URL       string   `json:"url,omitempty"`
	EventType []string `json:"event_types,omitempty"`
}

// Order represents an order.
type Order struct {
	ID          int64       `json:"id"`
	AuthAmount  float64     `json:"authAmount,omitempty"`
	FinalAmount float64     `json:"finalAmount,omitempty"`
	Currency    string      `json:"currency,omitempty"`
	CreateDate  string      `json:"createDate"`
	OrderItems  []OrderItem `json:"orderItems,omitempty"`
}

// OrderItem represents a line item in an order.
type OrderItem struct {
	ID       int64   `json:"id"`
	Type     string  `json:"type"`
	Name     string  `json:"name,omitempty"`
	Status   string  `json:"status,omitempty"`
	Price    float64 `json:"price"`
	TLD      string  `json:"tld,omitempty"`
	Duration int32   `json:"duration,omitempty"`
}

// Refund represents a refund.
type Refund struct {
	RefundID   int32   `json:"refundId"`
	OrderID    int32   `json:"orderId"`
	Amount     float64 `json:"amount"`
	Reason     string  `json:"reason,omitempty"`
	CreateDate string  `json:"createDate"`
}

// AccountInfo represents account information.
type AccountInfo struct {
	Username string  `json:"username"`
	Email    string  `json:"email"`
	Credit   float64 `json:"credit,omitempty"`
}

// AccountBalance represents the account credit balance.
type AccountBalance struct {
	Balance float64 `json:"balance"`
}

// SearchResult represents a domain search result.
type SearchResult struct {
	DomainName    string  `json:"domainName"`
	Sld           string  `json:"sld,omitempty"`
	Tld           string  `json:"tld,omitempty"`
	Purchasable   bool    `json:"purchasable"`
	Premium       bool    `json:"premium"`
	PurchasePrice float64 `json:"purchasePrice,omitempty"`
	PurchaseType  string  `json:"purchaseType,omitempty"`
	RenewalPrice  float64 `json:"renewalPrice,omitempty"`
}

// TLDPricing represents pricing for a TLD.
type TLDPricing struct {
	TLD                     string  `json:"tld"`
	Duration                int32   `json:"duration,omitempty"`
	RegistrationPrice       float64 `json:"registrationPrice"`
	RegistrationRetailPrice float64 `json:"registrationRetailPrice,omitempty"`
	RenewalPrice            float64 `json:"renewalPrice"`
	RenewalRetailPrice      float64 `json:"renewalRetailPrice,omitempty"`
	TransferInPrice         float64 `json:"transferInPrice,omitempty"`
	DomainRestorationPrice  float64 `json:"domainRestorationPrice,omitempty"`
}

// PremiumDomain represents a premium domain listing.
type PremiumDomain struct {
	DomainName string  `json:"domainName"`
	Price      float64 `json:"price"`
}

// -- Request types --

// CreateDomainRequest for domain registration.
type CreateDomainRequest struct {
	Domain        *Domain  `json:"domain"`
	PurchasePrice float64  `json:"purchasePrice,omitempty"`
	Years         int32    `json:"years,omitempty"`
	TLDReqs       []string `json:"tldRequirements,omitempty"`
}

// RenewDomainRequest for domain renewal.
type RenewDomainRequest struct {
	Years         int32   `json:"years,omitempty"`
	PurchasePrice float64 `json:"purchasePrice,omitempty"`
}

// CheckAvailabilityRequest for domain availability check.
type CheckAvailabilityRequest struct {
	DomainNames []string `json:"domainNames"`
}

// SearchRequest for domain search.
type SearchRequest struct {
	Keyword string   `json:"keyword"`
	TLDs    []string `json:"tldFilter,omitempty"`
	Timeout int32    `json:"timeout,omitempty"`
}

// CreateTransferRequest for domain transfer.
type CreateTransferRequest struct {
	DomainName    string    `json:"domainName"`
	AuthCode      string    `json:"authCode"`
	Privacy       bool      `json:"privacyEnabled,omitempty"`
	PurchasePrice float64   `json:"purchasePrice,omitempty"`
	Contacts      *Contacts `json:"contacts,omitempty"`
}

// SetNameserversRequest for setting domain nameservers.
type SetNameserversRequest struct {
	Nameservers []string `json:"nameservers"`
}

// -- Response types --

// ListDomainsResponse from GET /core/v1/domains
type ListDomainsResponse struct {
	Domains  []*Domain `json:"domains"`
	NextPage int32     `json:"nextPage,omitempty"`
	LastPage int32     `json:"lastPage,omitempty"`
}

// ListRecordsResponse from GET /core/v1/domains/{domain}/records
type ListRecordsResponse struct {
	Records  []*Record `json:"records"`
	NextPage int32     `json:"nextPage,omitempty"`
	LastPage int32     `json:"lastPage,omitempty"`
}

// CheckAvailabilityResponse from POST /core/v1/domains:checkAvailability
type CheckAvailabilityResponse struct {
	Results []*SearchResult `json:"results"`
}

// SearchResponse from POST /core/v1/domains:search
type SearchResponse struct {
	Results []*SearchResult `json:"results"`
}

// AuthCodeResponse from GET /core/v1/domains/{domain}:getAuthCode
type AuthCodeResponse struct {
	AuthCode string `json:"authCode"`
}

// ListTransfersResponse from GET /core/v1/transfers
type ListTransfersResponse struct {
	Transfers []*Transfer `json:"transfers"`
	NextPage  int32       `json:"nextPage,omitempty"`
	LastPage  int32       `json:"lastPage,omitempty"`
}

// ListOrdersResponse from GET /core/v1/orders
type ListOrdersResponse struct {
	Orders   []*Order `json:"orders"`
	NextPage int32    `json:"nextPage,omitempty"`
	LastPage int32    `json:"lastPage,omitempty"`
}

// ListRefundsResponse from GET /core/v1/refunds
type ListRefundsResponse struct {
	Refunds  []*Refund `json:"refunds"`
	NextPage int32     `json:"nextPage,omitempty"`
	LastPage int32     `json:"lastPage,omitempty"`
}

// ListDNSSECResponse from GET /core/v1/domains/{domain}/dnssec
type ListDNSSECResponse struct {
	DNSSECs  []*DNSSEC `json:"dnssec"`
	NextPage int32     `json:"nextPage,omitempty"`
	LastPage int32     `json:"lastPage,omitempty"`
}

// ListEmailForwardingResponse from GET /core/v1/domains/{domain}/email/forwarding
type ListEmailForwardingResponse struct {
	EmailForwarding []*EmailForwarding `json:"emailForwarding"`
	NextPage        int32              `json:"nextPage,omitempty"`
	LastPage        int32              `json:"lastPage,omitempty"`
}

// ListURLForwardingResponse from GET /core/v1/domains/{domain}/url/forwarding
type ListURLForwardingResponse struct {
	URLForwarding []*URLForwarding `json:"urlForwarding"`
	NextPage      int32            `json:"nextPage,omitempty"`
	LastPage      int32            `json:"lastPage,omitempty"`
}

// ListVanityNameserversResponse from GET /core/v1/domains/{domain}/vanity_nameservers
type ListVanityNameserversResponse struct {
	VanityNameservers []*VanityNameserver `json:"vanityNameservers"`
	NextPage          int32               `json:"nextPage,omitempty"`
	LastPage          int32               `json:"lastPage,omitempty"`
}

// ListWebhooksResponse from GET /core/v1/webhooks
type ListWebhooksResponse struct {
	Webhooks []*Webhook `json:"webhooks"`
	NextPage int32      `json:"nextPage,omitempty"`
	LastPage int32      `json:"lastPage,omitempty"`
}

// ListPremiumDomainsResponse from GET /core/v1/domains:premium
type ListPremiumDomainsResponse struct {
	Domains  []*PremiumDomain `json:"domains"`
	NextPage int32            `json:"nextPage,omitempty"`
	LastPage int32            `json:"lastPage,omitempty"`
}

// ListTLDPricingResponse from GET /core/v1/pricing/tlds
type ListTLDPricingResponse struct {
	Pricing  []*TLDPricing `json:"pricing"`
	NextPage int32         `json:"nextPage,omitempty"`
	LastPage int32         `json:"lastPage,omitempty"`
}

// DomainActionResponse for lock/unlock/autorenew/privacy operations.
type DomainActionResponse struct {
	Domain *Domain `json:"domain"`
}

// PurchasePrivacyRequest for purchasing whois privacy.
type PurchasePrivacyRequest struct {
	PurchasePrice float64 `json:"purchasePrice,omitempty"`
}
