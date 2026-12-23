package service

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const invoiceItemName = "生产生活服务"

type InvoiceEligibleOrder struct {
	ID         int64     `json:"id"`
	OutTradeNo string    `json:"out_trade_no"`
	Amount     float64   `json:"amount"`
	PayAmount  float64   `json:"pay_amount"`
	PaidAt     time.Time `json:"paid_at"`
}

type InvoiceRequestInput struct {
	OrderIDs    []int64 `json:"order_ids"`
	PaymentType string  `json:"payment_type"`
	InvoiceItem string  `json:"invoice_item"`
	Title       string  `json:"title"`
	TaxNumber   string  `json:"tax_number"`
	Email       string  `json:"email"`
	Phone       string  `json:"phone"`
	ReturnURL   string  `json:"return_url"`
}

type InvoiceRequestResult struct {
	ID             int64   `json:"id"`
	Status         string  `json:"status"`
	TotalAmount    float64 `json:"total_amount"`
	FeeRate        float64 `json:"fee_rate"`
	FeeAmount      float64 `json:"fee_amount"`
	PayableAmount  float64 `json:"payable_amount"`
	InvoiceCompany string  `json:"invoice_company"`
	InvoiceItem    string  `json:"invoice_item"`
	OrderIDs       []int64 `json:"order_ids"`
}

func invoiceFeeRate(amount float64) float64 {
	switch {
	case amount < invoiceMinimumOrderAmount:
		return 0
	case amount < 500:
		return 6
	case amount < 1600:
		return 5
	case amount < 4000:
		return 4
	case amount < 10000:
		return 3
	default:
		return 2
	}
}

// --- Order Status Constants ---

const (
	OrderStatusPending           = payment.OrderStatusPending
	OrderStatusPaid              = payment.OrderStatusPaid
	OrderStatusRecharging        = payment.OrderStatusRecharging
	OrderStatusCompleted         = payment.OrderStatusCompleted
	OrderStatusExpired           = payment.OrderStatusExpired
	OrderStatusCancelled         = payment.OrderStatusCancelled
	OrderStatusFailed            = payment.OrderStatusFailed
	OrderStatusRefundRequested   = payment.OrderStatusRefundRequested
	OrderStatusRefunding         = payment.OrderStatusRefunding
	OrderStatusPartiallyRefunded = payment.OrderStatusPartiallyRefunded
	OrderStatusRefunded          = payment.OrderStatusRefunded
	OrderStatusRefundFailed      = payment.OrderStatusRefundFailed
)

const (
	// defaultMaxPendingOrders and defaultOrderTimeoutMin are defined in
	// payment_config_service.go alongside other payment configuration defaults.
	paymentGraceMinutes = 5

	defaultPageSize    = 20
	maxPageSize        = 100
	topUsersLimit      = 10
	amountToleranceCNY = 0.01

	orderIDPrefix = "sub2_"
)

const paymentResumeSigningKeyEnv = "PAYMENT_RESUME_SIGNING_KEY"

// --- Types ---

// generateOutTradeNo creates a unique external order ID for payment providers.
// Format: sub2_20250409aB3kX9mQ (prefix + date + 8-char random)
func generateOutTradeNo() string {
	date := time.Now().Format("20060102")
	rnd := generateRandomString(8)
	return orderIDPrefix + date + rnd
}

func generateRandomString(n int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.IntN(len(charset))]
	}
	return string(b)
}

type CreateOrderRequest struct {
	UserID           int64
	TargetUserID     int64
	TargetUserEmail  string
	Amount           float64
	PaymentAmount    float64
	PaymentType      string
	OpenID           string
	ClientIP         string
	IsMobile         bool
	IsWeChatBrowser  bool
	SrcHost          string
	SrcURL           string
	ReturnURL        string
	PaymentSource    string
	OrderType        string
	PlanID           int64
	InvoiceRequestID int64
	Locale           string
}

type SubscriptionTargetUserOption struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type balanceSubscriptionTargetSearcher interface {
	SearchActiveUsersByKeyword(ctx context.Context, keyword string, limit int) ([]User, error)
}

type CreateOrderResponse struct {
	OrderID            int64                           `json:"order_id"`
	Amount             float64                         `json:"amount"`
	PayAmount          float64                         `json:"pay_amount"`
	FeeRate            float64                         `json:"fee_rate"`
	Status             string                          `json:"status"`
	ResultType         payment.CreatePaymentResultType `json:"result_type,omitempty"`
	PaymentType        string                          `json:"payment_type"`
	OutTradeNo         string                          `json:"out_trade_no,omitempty"`
	PayURL             string                          `json:"pay_url,omitempty"`
	QRCode             string                          `json:"qr_code,omitempty"`
	ClientSecret       string                          `json:"client_secret,omitempty"`
	IntentID           string                          `json:"intent_id,omitempty"`
	Currency           string                          `json:"currency,omitempty"`
	CountryCode        string                          `json:"country_code,omitempty"`
	PaymentEnv         string                          `json:"payment_env,omitempty"`
	OAuth              *payment.WechatOAuthInfo        `json:"oauth,omitempty"`
	JSAPI              *payment.WechatJSAPIPayload     `json:"jsapi,omitempty"`
	JSAPIPayload       *payment.WechatJSAPIPayload     `json:"jsapi_payload,omitempty"`
	ExpiresAt          time.Time                       `json:"expires_at"`
	PaymentMode        string                          `json:"payment_mode,omitempty"`
	ResumeToken        string                          `json:"resume_token,omitempty"`
	SubscriptionTarget *PaymentOrderSubscriptionTarget `json:"subscription_target,omitempty"`
}

type OrderListParams struct {
	Page        int
	PageSize    int
	Status      string
	OrderType   string
	PaymentType string
	Keyword     string
}

type RefundPlan struct {
	OrderID         int64
	Order           *dbent.PaymentOrder
	RefundAmount    float64
	GatewayAmount   float64
	Reason          string
	Force           bool
	DeductBalance   bool
	DeductionType   string
	BalanceToDeduct float64
	SubDaysToDeduct int
	SubscriptionID  int64
}

type RefundResult struct {
	Success         bool    `json:"success"`
	Warning         string  `json:"warning,omitempty"`
	RequireForce    bool    `json:"require_force,omitempty"`
	BalanceDeducted float64 `json:"balance_deducted,omitempty"`
	SubDaysDeducted int     `json:"subscription_days_deducted,omitempty"`
}

type DashboardStats struct {
	TodayAmount   float64 `json:"today_amount"`
	TotalAmount   float64 `json:"total_amount"`
	TodayCount    int     `json:"today_count"`
	TotalCount    int     `json:"total_count"`
	AvgAmount     float64 `json:"avg_amount"`
	PendingOrders int     `json:"pending_orders"`

	DailySeries    []DailyStats        `json:"daily_series"`
	PaymentMethods []PaymentMethodStat `json:"payment_methods"`
	TopUsers       []TopUserStat       `json:"top_users"`
}

type DailyStats struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
	Count  int     `json:"count"`
}

type PaymentMethodStat struct {
	Type      string  `json:"type"`
	Amount    float64 `json:"amount"`
	AmountCNY float64 `json:"amount_cny"`
	Currency  string  `json:"currency"`
	Count     int     `json:"count"`
}

type TopUserStat struct {
	UserID     int64   `json:"user_id"`
	Email      string  `json:"email"`
	Amount     float64 `json:"amount"`
	RMBAmount  float64 `json:"rmb_amount"`
	USDTAmount float64 `json:"usdt_amount"`
}

// --- Service ---

type PaymentService struct {
	providerMu               sync.Mutex
	providersLoaded          bool
	entClient                *dbent.Client
	registry                 *payment.Registry
	loadBalancer             payment.LoadBalancer
	redeemService            *RedeemService
	subscriptionSvc          *SubscriptionService
	configService            *PaymentConfigService
	userRepo                 UserRepository
	groupRepo                GroupRepository
	resumeService            *PaymentResumeService
	affiliateService         *AffiliateService
	freeQuotaService         *FreeQuotaService
	notificationEmailService *NotificationEmailService
}

func NewPaymentService(entClient *dbent.Client, registry *payment.Registry, loadBalancer payment.LoadBalancer, redeemService *RedeemService, subscriptionSvc *SubscriptionService, configService *PaymentConfigService, userRepo UserRepository, groupRepo GroupRepository, affiliateService *AffiliateService) *PaymentService {
	svc := &PaymentService{entClient: entClient, registry: registry, loadBalancer: newVisibleMethodLoadBalancer(loadBalancer, configService), redeemService: redeemService, subscriptionSvc: subscriptionSvc, configService: configService, userRepo: userRepo, groupRepo: groupRepo, affiliateService: affiliateService}
	svc.resumeService = psNewPaymentResumeService(configService)
	return svc
}

func (s *PaymentService) SetNotificationEmailService(notificationEmailService *NotificationEmailService) {
	s.notificationEmailService = notificationEmailService
}

func (s *PaymentService) SetFreeQuotaService(freeQuotaService *FreeQuotaService) {
	s.freeQuotaService = freeQuotaService
}

func (s *PaymentService) CanUseBalanceSubscriptionPurchase(ctx context.Context, userID int64) bool {
	if userID <= 0 || s.userRepo == nil {
		return false
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return false
	}
	return user.Status == payment.EntityStatusActive && user.AllowBalanceSubscriptionPurchase
}

func (s *PaymentService) SearchBalanceSubscriptionTargets(ctx context.Context, userID int64, keyword string, limit int) ([]SubscriptionTargetUserOption, error) {
	if userID <= 0 || s.userRepo == nil {
		return nil, infraerrors.Unauthorized("UNAUTHENTICATED", "user not authenticated")
	}

	requester, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || requester == nil {
		return nil, infraerrors.NotFound("USER_NOT_FOUND", "user not found")
	}
	if requester.Status != payment.EntityStatusActive || !requester.AllowBalanceSubscriptionPurchase {
		return nil, infraerrors.Forbidden("BALANCE_SUBSCRIPTION_NOT_ALLOWED", "balance subscription purchase is not enabled for this user")
	}

	keyword = strings.TrimSpace(keyword)
	if len([]rune(keyword)) < 2 {
		return []SubscriptionTargetUserOption{}, nil
	}
	if limit <= 0 || limit > 10 {
		limit = 8
	}

	searcher, ok := s.userRepo.(balanceSubscriptionTargetSearcher)
	if !ok {
		return nil, fmt.Errorf("user repository does not support subscription target search")
	}
	users, err := searcher.SearchActiveUsersByKeyword(ctx, keyword, limit)
	if err != nil {
		return nil, err
	}

	out := make([]SubscriptionTargetUserOption, 0, len(users))
	for _, user := range users {
		if user.ID <= 0 || strings.TrimSpace(user.Email) == "" {
			continue
		}
		out = append(out, SubscriptionTargetUserOption{
			ID:       user.ID,
			Email:    user.Email,
			Username: user.Username,
		})
	}
	return out, nil
}

// --- Provider Registry ---

// EnsureProviders lazily initializes the provider registry on first call.
func (s *PaymentService) EnsureProviders(ctx context.Context) {
	s.providerMu.Lock()
	defer s.providerMu.Unlock()
	if !s.providersLoaded {
		s.loadProviders(ctx)
		s.providersLoaded = true
	}
}

// RefreshProviders clears and re-registers all providers from the database.
func (s *PaymentService) RefreshProviders(ctx context.Context) {
	s.providerMu.Lock()
	defer s.providerMu.Unlock()
	s.registry.Clear()
	s.loadProviders(ctx)
	s.providersLoaded = true
}

func (s *PaymentService) loadProviders(ctx context.Context) {
	instances, err := s.entClient.PaymentProviderInstance.Query().
		Where(paymentproviderinstance.EnabledEQ(true)).
		All(ctx)
	if err != nil {
		slog.Error("[PaymentService] failed to query provider instances", "error", err)
		return
	}
	for _, inst := range instances {
		cfg, err := s.loadBalancer.GetInstanceConfig(ctx, int64(inst.ID))
		if err != nil {
			slog.Warn("[PaymentService] failed to decrypt config for instance", "instanceID", inst.ID, "error", err)
			continue
		}
		if inst.PaymentMode != "" {
			cfg["paymentMode"] = inst.PaymentMode
		}
		instID := fmt.Sprintf("%d", inst.ID)
		p, err := provider.CreateProvider(inst.ProviderKey, instID, cfg)
		if err != nil {
			slog.Warn("[PaymentService] failed to create provider for instance", "instanceID", inst.ID, "key", inst.ProviderKey, "error", err)
			continue
		}
		s.registry.Register(p)
	}
}

// --- Helpers ---

func psIsRefundStatus(s string) bool {
	switch s {
	case OrderStatusRefundRequested, OrderStatusRefunding, OrderStatusPartiallyRefunded, OrderStatusRefunded, OrderStatusRefundFailed:
		return true
	}
	return false
}

func psErrMsg(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func psNilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (s *PaymentService) paymentResume() *PaymentResumeService {
	if s.resumeService != nil {
		return s.resumeService
	}
	return psNewPaymentResumeService(s.configService)
}

func NewLegacyAwarePaymentResumeService(legacyKey []byte) *PaymentResumeService {
	return newLegacyAwarePaymentResumeService(legacyKey)
}

func psNewPaymentResumeService(configService *PaymentConfigService) *PaymentResumeService {
	return newLegacyAwarePaymentResumeService(psResumeLegacyVerificationKey(configService))
}

func newLegacyAwarePaymentResumeService(legacyKey []byte) *PaymentResumeService {
	signingKey, verifyFallbacks := resolvePaymentResumeSigningKeys(legacyKey)
	return NewPaymentResumeService(signingKey, verifyFallbacks...)
}

func psResumeLegacyVerificationKey(configService *PaymentConfigService) []byte {
	if configService == nil {
		return nil
	}
	return configService.encryptionKey
}

func resolvePaymentResumeSigningKeys(legacyKey []byte) ([]byte, [][]byte) {
	signingKey := parsePaymentResumeSigningKey(os.Getenv(paymentResumeSigningKeyEnv))
	if len(signingKey) == 0 {
		if len(legacyKey) == 0 {
			return nil, nil
		}
		return legacyKey, nil
	}
	if len(legacyKey) == 0 || bytes.Equal(legacyKey, signingKey) {
		return signingKey, nil
	}
	return signingKey, [][]byte{legacyKey}
}

func parsePaymentResumeSigningKey(raw string) []byte {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if len(raw) >= 64 && len(raw)%2 == 0 {
		if decoded, err := hex.DecodeString(raw); err == nil && len(decoded) > 0 {
			return decoded
		}
	}
	return []byte(raw)
}

func psSliceContains(sl []string, s string) bool {
	for _, v := range sl {
		if v == s {
			return true
		}
	}
	return false
}

// Subscription validity period unit constants.
const (
	validityUnitWeek  = "week"
	validityUnitMonth = "month"
)

func psComputeValidityDays(days int, unit string) int {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case validityUnitWeek, "weeks":
		return days * 7
	case validityUnitMonth, "months":
		return days * 30
	default:
		return days
	}
}

func psStartOfDayUTC(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func applyPagination(pageSize, page int) (size, pg int) {
	size = pageSize
	if size <= 0 {
		size = defaultPageSize
	}
	if size > maxPageSize {
		size = maxPageSize
	}
	pg = page
	if pg < 1 {
		pg = 1
	}
	return size, pg
}
