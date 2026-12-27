package servicename

type ServiceName string

func (sn ServiceName) ToString() string {
	return string(sn)
}

const (
	AccountService          ServiceName = "account-service"
	ApplicationService      ServiceName = "application-service"
	CustomerService         ServiceName = "customer-service"
	IdentityService         ServiceName = "identity-service"
	PaymentService          ServiceName = "payment-service"
	RiskService             ServiceName = "risk-service"
	NotificationService     ServiceName = "notification-service"
	TransactionLimitService ServiceName = "transaction-limit-service"
	AccountingEntryService  ServiceName = "accounting-entry-service"
)
