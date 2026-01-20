package enum

type SuratStatus string

const (
	SuratStatusDraft        SuratStatus = "draft"
	SuratStatusSubmitted    SuratStatus = "submitted"
	SuratStatusNeedRevision SuratStatus = "need_revision"
	SuratStatusArchived     SuratStatus = "archived"
	SuratStatusDone         SuratStatus = "done"
)

type AgreementAction string

const (
	AgreementActionSubmit  AgreementAction = "submit"
	AgreementActionReject  AgreementAction = "reject"
	AgreementActionApprove AgreementAction = "approve"
)

type StatusForMe string

const (
	MeStatusNeedAction StatusForMe = "need_action"
	MeStatusOngoing    StatusForMe = "on_going"
	MeStatusDone       StatusForMe = "done"
)
