package gateway

type Container struct {
	File          File
	Mailer        Mailer
	PolicyChecker PolicyChecker
	TaskRunner    TaskRunner
	Accounts      Account
	JobPubSub     JobPubSub
	Authorization Authorization
}
