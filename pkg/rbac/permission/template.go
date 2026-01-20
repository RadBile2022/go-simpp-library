package permission

const (
	SuperAdmin = iota

	Maker
	Checker
	Approver

	User
	Provider

	ReadSuratPermintaan
	CreateSuratPermintaan
	UpdateSuratPermintaan
	DeleteSuratPermintaan

	ReadSuratPenawaran
	CreateSuratPenawaran
	UpdateSuratPenawaran
	DeleteSuratPenawaran

	ReadRiasalahRapat
	CreateRiasalahRapat
	UpdateRiasalahRapat
	DeleteRisalahRapat

	ReadBAKesepakatan
	CreateBAKesepakatan
	UpdateBAKesepakatan
	DeleteBAKesepakatan

	ReadSuratPenugasan
	CreateSuratPenugasan
	UpdateSuratPenugasan
	DeleteSuratPenugasan

	ViewDashboard

	ReadBAPenutupan
	CreateBAPenutupan
	UpdateBAPenutupan
	DeleteBAPenutupan

	ReadUser
	CreateUser
	UpdateUser
	DeleteUser

	ReadInstitute
	CreateInstitute
	UpdateInstitute
	DeleteInstitute

	Claim
	CreateClaimProject
	UpdateClaimProject
	CreateClaimRequest
	UpdateClaimRequest
	ClaimReview

	ReadRealizationMM
	CreateRealizationMM
	UpdateRealizationMM
	ReadRealizationRBT
	UpdateRealizationRBT

	ReadContract
	CreateContract
	UpdateContract
	DeleteContract

	ReadTimesheet
	CreateTimesheet
	UpdateTimesheet
	DeleteTimesheet

	ReadProjectIssueStrategis
	CreateProjectIssueStrategis
	UpdateProjectIssueStrategis
	DeleteProjectIssueStrategis

	ViewDashboardMM

	ReadBAKesepakatanClaim
	CreateBAKesepakatanClaim
	UpdateBAKesepakatanClaim
	DeleteBAKesepakatanClaim

	ReadBAKesepakatanPA   = 63 // Duplicate value of ReadBAKesepakatanClaim
	CreateBAKesepakatanPA = 64 // Duplicate value of CreateBAKesepakatanClaim
	UpdateBAKesepakatanPA = 65 // Duplicate value of UpdateBAKesepakatanClaim
	DeleteBAKesepakatanPA = 66 // Duplicate value of DeleteBAKesepakatanClaim

	ReadAmandemen = iota - 4 // Adjusting iota regardless of previous duplicate constants
	CreateAmandemen
	UpdateAmandemen
	DeleteAmandemen

	ReadProject
	CreateProject
	UpdateProject
	DeleteProject

	ReadProjectMonitoring
	CreateProjectMonitoring
	UpdateProjectMonitoring
	DeleteProjectMonitoring

	ReadProjectIssueHarian
	CreateProjectIssueHarian
	UpdateProjectIssueHarian
	DeleteProjectIssueHarian

	UpdateStatusProjectIssueStrategis

	ReadPratinjauTimesheet

	ArchiveContract
	UpdateDokumenContract

	ReadPratinjauMM
	ReadTimesheetProject
	ArchiveSuratPenugasan

	ManagePriceIndex

	ReadPriceAdjustment
	CreatePriceAdjustment
	UpdatePriceAdjustment
	DeletePriceAdjustment
)
