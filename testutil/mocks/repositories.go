package mocks

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/litegate/lite-gate/internal/domain"
	"github.com/litegate/lite-gate/internal/repository"
)

// MockFlagRepository implements repository.FlagRepository for testing
type MockFlagRepository struct {
	CreateFunc                  func(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error)
	GetByIDFunc                 func(ctx context.Context, id uuid.UUID) (*domain.Flag, error)
	GetByKeyFunc                func(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error)
	ListByProjectFunc           func(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error)
	ListByProjectPaginatedFunc  func(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput, includeDeleted bool) (domain.PaginatedResult[domain.Flag], error)
	UpdateFunc                  func(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error)
	DeleteFunc                  func(ctx context.Context, id uuid.UUID) error
	GetFlagEnvironmentFunc      func(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error)
	SetFlagEnabledFunc          func(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error
	SetRolloutPercentageFunc    func(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error
	ListByEnvironmentFunc       func(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error)
	RestoreFunc                 func(ctx context.Context, id uuid.UUID) error
	ListByProjectWithFilterFunc func(ctx context.Context, projectID uuid.UUID, includeDeleted bool) ([]domain.Flag, error)
	GetFlagsWithRulesFunc       func(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithRules, error)
}

func (m *MockFlagRepository) Create(ctx context.Context, input domain.CreateFlagInput) (*domain.Flag, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockFlagRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Flag, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockFlagRepository) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Flag, error) {
	if m.GetByKeyFunc != nil {
		return m.GetByKeyFunc(ctx, projectID, key)
	}
	return nil, domain.ErrNotFound
}

func (m *MockFlagRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Flag, error) {
	if m.ListByProjectFunc != nil {
		return m.ListByProjectFunc(ctx, projectID)
	}
	return nil, nil
}

func (m *MockFlagRepository) ListByProjectPaginated(ctx context.Context, projectID uuid.UUID, pagination domain.PaginationInput, includeDeleted bool) (domain.PaginatedResult[domain.Flag], error) {
	if m.ListByProjectPaginatedFunc != nil {
		return m.ListByProjectPaginatedFunc(ctx, projectID, pagination, includeDeleted)
	}
	return domain.PaginatedResult[domain.Flag]{}, nil
}

func (m *MockFlagRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFlagInput) (*domain.Flag, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockFlagRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockFlagRepository) GetFlagEnvironment(ctx context.Context, flagID, envID uuid.UUID) (*domain.FlagEnvironment, error) {
	if m.GetFlagEnvironmentFunc != nil {
		return m.GetFlagEnvironmentFunc(ctx, flagID, envID)
	}
	return nil, domain.ErrNotFound
}

func (m *MockFlagRepository) SetFlagEnabled(ctx context.Context, flagID, envID uuid.UUID, enabled bool) error {
	if m.SetFlagEnabledFunc != nil {
		return m.SetFlagEnabledFunc(ctx, flagID, envID, enabled)
	}
	return nil
}

func (m *MockFlagRepository) SetRolloutPercentage(ctx context.Context, flagID, envID uuid.UUID, percentage *int) error {
	if m.SetRolloutPercentageFunc != nil {
		return m.SetRolloutPercentageFunc(ctx, flagID, envID, percentage)
	}
	return nil
}

func (m *MockFlagRepository) ListByEnvironment(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithEnvironment, error) {
	if m.ListByEnvironmentFunc != nil {
		return m.ListByEnvironmentFunc(ctx, envID)
	}
	return nil, nil
}

// ... (methods) ...

func (m *MockFlagRepository) Restore(ctx context.Context, id uuid.UUID) error {
	if m.RestoreFunc != nil {
		return m.RestoreFunc(ctx, id)
	}
	return nil
}

func (m *MockFlagRepository) ListByProjectWithFilter(ctx context.Context, projectID uuid.UUID, includeDeleted bool) ([]domain.Flag, error) {
	if m.ListByProjectWithFilterFunc != nil {
		return m.ListByProjectWithFilterFunc(ctx, projectID, includeDeleted)
	}
	return nil, nil
}

func (m *MockFlagRepository) GetFlagsWithRules(ctx context.Context, envID uuid.UUID) ([]domain.FlagWithRules, error) {
	if m.GetFlagsWithRulesFunc != nil {
		return m.GetFlagsWithRulesFunc(ctx, envID)
	}
	return nil, nil
}

// MockRuleRepository implements repository.RuleRepository for testing
type MockRuleRepository struct {
	CreateFunc           func(ctx context.Context, input domain.CreateRuleInput) (*domain.Rule, error)
	GetByIDFunc          func(ctx context.Context, id uuid.UUID) (*domain.Rule, error)
	ListByFlagAndEnvFunc func(ctx context.Context, flagID, envID uuid.UUID) ([]domain.Rule, error)
	UpdateFunc           func(ctx context.Context, id uuid.UUID, input domain.UpdateRuleInput) (*domain.Rule, error)
	ReorderFunc          func(ctx context.Context, flagID, envID uuid.UUID, ruleIDs []uuid.UUID) error
	DeleteFunc           func(ctx context.Context, id uuid.UUID) error
}

func (m *MockRuleRepository) Create(ctx context.Context, input domain.CreateRuleInput) (*domain.Rule, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockRuleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Rule, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockRuleRepository) ListByFlagAndEnv(ctx context.Context, flagID, envID uuid.UUID) ([]domain.Rule, error) {
	if m.ListByFlagAndEnvFunc != nil {
		return m.ListByFlagAndEnvFunc(ctx, flagID, envID)
	}
	return nil, nil
}

func (m *MockRuleRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateRuleInput) (*domain.Rule, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockRuleRepository) Reorder(ctx context.Context, flagID, envID uuid.UUID, ruleIDs []uuid.UUID) error {
	if m.ReorderFunc != nil {
		return m.ReorderFunc(ctx, flagID, envID, ruleIDs)
	}
	return nil
}

func (m *MockRuleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

// MockSegmentRepository implements repository.SegmentRepository for testing
type MockSegmentRepository struct {
	CreateFunc        func(ctx context.Context, input domain.CreateSegmentInput) (*domain.Segment, error)
	GetByIDFunc       func(ctx context.Context, id uuid.UUID) (*domain.Segment, error)
	GetByKeyFunc      func(ctx context.Context, projectID uuid.UUID, key string) (*domain.Segment, error)
	ListByProjectFunc func(ctx context.Context, projectID uuid.UUID) ([]domain.Segment, error)
	UpdateFunc        func(ctx context.Context, id uuid.UUID, input domain.UpdateSegmentInput) (*domain.Segment, error)
	DeleteFunc        func(ctx context.Context, id uuid.UUID) error
	GetByIDsFunc      func(ctx context.Context, ids []uuid.UUID) ([]domain.Segment, error)
}

func (m *MockSegmentRepository) Create(ctx context.Context, input domain.CreateSegmentInput) (*domain.Segment, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockSegmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Segment, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockSegmentRepository) GetByKey(ctx context.Context, projectID uuid.UUID, key string) (*domain.Segment, error) {
	if m.GetByKeyFunc != nil {
		return m.GetByKeyFunc(ctx, projectID, key)
	}
	return nil, domain.ErrNotFound
}

func (m *MockSegmentRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Segment, error) {
	if m.ListByProjectFunc != nil {
		return m.ListByProjectFunc(ctx, projectID)
	}
	return nil, nil
}

func (m *MockSegmentRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateSegmentInput) (*domain.Segment, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockSegmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockSegmentRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Segment, error) {
	if m.GetByIDsFunc != nil {
		return m.GetByIDsFunc(ctx, ids)
	}
	return nil, nil
}

// MockUserRepository implements repository.UserRepository for testing
type MockUserRepository struct {
	CreateFunc                 func(ctx context.Context, input domain.CreateUserInput) (*domain.User, error)
	GetByIDFunc                func(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmailFunc             func(ctx context.Context, email string) (*domain.User, error)
	GetByEmailWithPasswordFunc func(ctx context.Context, email string) (*domain.User, error)
	GetByProviderFunc          func(ctx context.Context, provider, providerID string) (*domain.User, error)
	CreateWithPasswordFunc     func(ctx context.Context, email, name, passwordHash string) (*domain.User, error)
	UpdateFunc                 func(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error)
	UpdateLastLoginFunc        func(ctx context.Context, id uuid.UUID) error
	WithTransactionFunc        func(tx repository.DBExecutor) repository.UserRepository
}

func (m *MockUserRepository) Create(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if m.GetByEmailFunc != nil {
		return m.GetByEmailFunc(ctx, email)
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepository) GetByEmailWithPassword(ctx context.Context, email string) (*domain.User, error) {
	if m.GetByEmailWithPasswordFunc != nil {
		return m.GetByEmailWithPasswordFunc(ctx, email)
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepository) GetByProvider(ctx context.Context, provider, providerID string) (*domain.User, error) {
	if m.GetByProviderFunc != nil {
		return m.GetByProviderFunc(ctx, provider, providerID)
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepository) CreateWithPassword(ctx context.Context, email, name, passwordHash string) (*domain.User, error) {
	if m.CreateWithPasswordFunc != nil {
		return m.CreateWithPasswordFunc(ctx, email, name, passwordHash)
	}
	return nil, nil
}

func (m *MockUserRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockUserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	if m.UpdateLastLoginFunc != nil {
		return m.UpdateLastLoginFunc(ctx, id)
	}
	return nil
}

func (m *MockUserRepository) WithTransaction(tx repository.DBExecutor) repository.UserRepository {
	if m.WithTransactionFunc != nil {
		return m.WithTransactionFunc(tx)
	}
	return m
}

// MockEnvironmentRepository implements repository.EnvironmentRepository for testing
type MockEnvironmentRepository struct {
	CreateFunc         func(ctx context.Context, input domain.CreateEnvironmentInput) (*domain.Environment, error)
	GetByIDFunc        func(ctx context.Context, id uuid.UUID) (*domain.Environment, error)
	GetBySDKKeyFunc    func(ctx context.Context, sdkKey string) (*domain.Environment, error)
	GetByClientKeyFunc func(ctx context.Context, clientKey string) (*domain.Environment, error)
	ListByProjectFunc  func(ctx context.Context, projectID uuid.UUID) ([]domain.Environment, error)
	UpdateFunc         func(ctx context.Context, id uuid.UUID, input domain.UpdateEnvironmentInput) (*domain.Environment, error)
	RotateSDKKeyFunc   func(ctx context.Context, id uuid.UUID) (*domain.Environment, error)
	DeleteFunc         func(ctx context.Context, id uuid.UUID) error
}

func (m *MockEnvironmentRepository) Create(ctx context.Context, input domain.CreateEnvironmentInput) (*domain.Environment, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockEnvironmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockEnvironmentRepository) GetBySDKKey(ctx context.Context, sdkKey string) (*domain.Environment, error) {
	if m.GetBySDKKeyFunc != nil {
		return m.GetBySDKKeyFunc(ctx, sdkKey)
	}
	return nil, domain.ErrNotFound
}

func (m *MockEnvironmentRepository) GetByClientKey(ctx context.Context, clientKey string) (*domain.Environment, error) {
	if m.GetByClientKeyFunc != nil {
		return m.GetByClientKeyFunc(ctx, clientKey)
	}
	return nil, domain.ErrNotFound
}

func (m *MockEnvironmentRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Environment, error) {
	if m.ListByProjectFunc != nil {
		return m.ListByProjectFunc(ctx, projectID)
	}
	return nil, nil
}

func (m *MockEnvironmentRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateEnvironmentInput) (*domain.Environment, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockEnvironmentRepository) RotateSDKKey(ctx context.Context, id uuid.UUID) (*domain.Environment, error) {
	if m.RotateSDKKeyFunc != nil {
		return m.RotateSDKKeyFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockEnvironmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

// MockOrganizationRepository implements repository.OrganizationRepository for testing
type MockOrganizationRepository struct {
	CreateFunc           func(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error)
	GetByIDFunc          func(ctx context.Context, id uuid.UUID) (*domain.Organization, error)
	GetBySlugFunc        func(ctx context.Context, slug string) (*domain.Organization, error)
	ListByUserFunc       func(ctx context.Context, userID uuid.UUID) ([]domain.Organization, error)
	UpdateFunc           func(ctx context.Context, id uuid.UUID, input domain.UpdateOrganizationInput) (*domain.Organization, error)
	DeleteFunc           func(ctx context.Context, id uuid.UUID) error
	AddMemberFunc        func(ctx context.Context, orgID uuid.UUID, input domain.AddOrganizationMemberInput) (*domain.OrganizationMember, error)
	GetMemberFunc        func(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationMember, error)
	ListMembersFunc      func(ctx context.Context, orgID uuid.UUID) ([]domain.OrganizationMember, error)
	UpdateMemberRoleFunc func(ctx context.Context, orgID, userID uuid.UUID, role domain.OrganizationRole) error
	RemoveMemberFunc     func(ctx context.Context, orgID, userID uuid.UUID) error
	GetUserRoleFunc      func(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationRole, error)
	WithTransactionFunc  func(tx repository.DBExecutor) repository.OrganizationRepository
}

func (m *MockOrganizationRepository) Create(ctx context.Context, input domain.CreateOrganizationInput) (*domain.Organization, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockOrganizationRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Organization, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockOrganizationRepository) GetBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	if m.GetBySlugFunc != nil {
		return m.GetBySlugFunc(ctx, slug)
	}
	return nil, domain.ErrNotFound
}

func (m *MockOrganizationRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Organization, error) {
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockOrganizationRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateOrganizationInput) (*domain.Organization, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockOrganizationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockOrganizationRepository) AddMember(ctx context.Context, orgID uuid.UUID, input domain.AddOrganizationMemberInput) (*domain.OrganizationMember, error) {
	if m.AddMemberFunc != nil {
		return m.AddMemberFunc(ctx, orgID, input)
	}
	return nil, nil
}

func (m *MockOrganizationRepository) GetMember(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationMember, error) {
	if m.GetMemberFunc != nil {
		return m.GetMemberFunc(ctx, orgID, userID)
	}
	return nil, domain.ErrNotFound
}

func (m *MockOrganizationRepository) ListMembers(ctx context.Context, orgID uuid.UUID) ([]domain.OrganizationMember, error) {
	if m.ListMembersFunc != nil {
		return m.ListMembersFunc(ctx, orgID)
	}
	return nil, nil
}

func (m *MockOrganizationRepository) UpdateMemberRole(ctx context.Context, orgID, userID uuid.UUID, role domain.OrganizationRole) error {
	if m.UpdateMemberRoleFunc != nil {
		return m.UpdateMemberRoleFunc(ctx, orgID, userID, role)
	}
	return nil
}

func (m *MockOrganizationRepository) RemoveMember(ctx context.Context, orgID, userID uuid.UUID) error {
	if m.RemoveMemberFunc != nil {
		return m.RemoveMemberFunc(ctx, orgID, userID)
	}
	return nil
}

func (m *MockOrganizationRepository) GetUserRole(ctx context.Context, orgID, userID uuid.UUID) (*domain.OrganizationRole, error) {
	if m.GetUserRoleFunc != nil {
		return m.GetUserRoleFunc(ctx, orgID, userID)
	}
	return nil, nil
}

func (m *MockOrganizationRepository) WithTransaction(tx repository.DBExecutor) repository.OrganizationRepository {
	if m.WithTransactionFunc != nil {
		return m.WithTransactionFunc(tx)
	}
	return m
}

// MockPermissionRepository implements repository.PermissionRepository for testing
type MockPermissionRepository struct {
	GetUserPermissionsFunc    func(ctx context.Context, userID, orgID uuid.UUID, projectID *uuid.UUID) (*domain.UserPermissions, error)
	CanAccessOrganizationFunc func(ctx context.Context, userID, orgID uuid.UUID) (bool, error)
	CanAccessProjectFunc      func(ctx context.Context, userID, projectID uuid.UUID) (bool, error)
}

func (m *MockPermissionRepository) GetUserPermissions(ctx context.Context, userID, orgID uuid.UUID, projectID *uuid.UUID) (*domain.UserPermissions, error) {
	if m.GetUserPermissionsFunc != nil {
		return m.GetUserPermissionsFunc(ctx, userID, orgID, projectID)
	}
	return nil, nil
}

func (m *MockPermissionRepository) CanAccessOrganization(ctx context.Context, userID, orgID uuid.UUID) (bool, error) {
	if m.CanAccessOrganizationFunc != nil {
		return m.CanAccessOrganizationFunc(ctx, userID, orgID)
	}
	return false, nil
}

func (m *MockPermissionRepository) CanAccessProject(ctx context.Context, userID, projectID uuid.UUID) (bool, error) {
	if m.CanAccessProjectFunc != nil {
		return m.CanAccessProjectFunc(ctx, userID, projectID)
	}
	return false, nil
}

// MockProjectRepository implements repository.ProjectRepository for testing
type MockProjectRepository struct {
	CreateFunc             func(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	GetByIDFunc            func(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	GetByKeyFunc           func(ctx context.Context, key string) (*domain.Project, error)
	ListFunc               func(ctx context.Context) ([]domain.Project, error)
	ListByOrganizationFunc func(ctx context.Context, orgID uuid.UUID) ([]domain.Project, error)
	ListByUserFunc         func(ctx context.Context, userID uuid.UUID) ([]domain.Project, error)
	UpdateFunc             func(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error)
	DeleteFunc             func(ctx context.Context, id uuid.UUID) error
}

func (m *MockProjectRepository) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockProjectRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockProjectRepository) GetByKey(ctx context.Context, key string) (*domain.Project, error) {
	if m.GetByKeyFunc != nil {
		return m.GetByKeyFunc(ctx, key)
	}
	return nil, domain.ErrNotFound
}

func (m *MockProjectRepository) List(ctx context.Context) ([]domain.Project, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx)
	}
	return nil, nil
}

func (m *MockProjectRepository) ListByOrganization(ctx context.Context, orgID uuid.UUID) ([]domain.Project, error) {
	if m.ListByOrganizationFunc != nil {
		return m.ListByOrganizationFunc(ctx, orgID)
	}
	return nil, nil
}

func (m *MockProjectRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Project, error) {
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockProjectRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

// MockWebhookRepository implements repository.WebhookRepository for testing
type MockWebhookRepository struct {
	CreateFunc                func(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error)
	GetByIDFunc               func(ctx context.Context, id uuid.UUID) (*domain.Webhook, error)
	ListByProjectFunc         func(ctx context.Context, projectID uuid.UUID) ([]domain.Webhook, error)
	ListByProjectAndEventFunc func(ctx context.Context, projectID uuid.UUID, event domain.WebhookEventType) ([]domain.Webhook, error)
	UpdateFunc                func(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error)
	DeleteFunc                func(ctx context.Context, id uuid.UUID) error
	CreateDeliveryFunc        func(ctx context.Context, delivery *domain.WebhookDelivery) error
	UpdateDeliveryFunc        func(ctx context.Context, id uuid.UUID, status int, body string, success bool) error
	ListDeliveriesFunc        func(ctx context.Context, webhookID uuid.UUID, limit int) ([]domain.WebhookDelivery, error)
}

func (m *MockWebhookRepository) Create(ctx context.Context, input domain.CreateWebhookInput) (*domain.Webhook, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockWebhookRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Webhook, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockWebhookRepository) ListByProject(ctx context.Context, projectID uuid.UUID) ([]domain.Webhook, error) {
	if m.ListByProjectFunc != nil {
		return m.ListByProjectFunc(ctx, projectID)
	}
	return nil, nil
}

func (m *MockWebhookRepository) ListByProjectAndEvent(ctx context.Context, projectID uuid.UUID, event domain.WebhookEventType) ([]domain.Webhook, error) {
	if m.ListByProjectAndEventFunc != nil {
		return m.ListByProjectAndEventFunc(ctx, projectID, event)
	}
	return nil, nil
}

func (m *MockWebhookRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateWebhookInput) (*domain.Webhook, error) {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, input)
	}
	return nil, nil
}

func (m *MockWebhookRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockWebhookRepository) CreateDelivery(ctx context.Context, delivery *domain.WebhookDelivery) error {
	if m.CreateDeliveryFunc != nil {
		return m.CreateDeliveryFunc(ctx, delivery)
	}
	return nil
}

func (m *MockWebhookRepository) UpdateDelivery(ctx context.Context, id uuid.UUID, status int, body string, success bool) error {
	if m.UpdateDeliveryFunc != nil {
		return m.UpdateDeliveryFunc(ctx, id, status, body, success)
	}
	return nil
}

func (m *MockWebhookRepository) ListDeliveries(ctx context.Context, webhookID uuid.UUID, limit int) ([]domain.WebhookDelivery, error) {
	if m.ListDeliveriesFunc != nil {
		return m.ListDeliveriesFunc(ctx, webhookID, limit)
	}
	return nil, nil
}

// MockScheduledChangeRepository implements repository.ScheduledChangeRepository for testing
type MockScheduledChangeRepository struct {
	CreateFunc       func(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error)
	GetByIDFunc      func(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error)
	ListByFlagFunc   func(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.ScheduledChange, error)
	ListPendingFunc  func(ctx context.Context, before time.Time) ([]domain.ScheduledChange, error)
	CancelFunc       func(ctx context.Context, id uuid.UUID) error
	MarkExecutedFunc func(ctx context.Context, id uuid.UUID) error
	MarkFailedFunc   func(ctx context.Context, id uuid.UUID, errorMsg string) error
}

func (m *MockScheduledChangeRepository) Create(ctx context.Context, input domain.CreateScheduledChangeInput) (*domain.ScheduledChange, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockScheduledChangeRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.ScheduledChange, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockScheduledChangeRepository) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.ScheduledChange, error) {
	if m.ListByFlagFunc != nil {
		return m.ListByFlagFunc(ctx, flagID, limit)
	}
	return nil, nil
}

func (m *MockScheduledChangeRepository) ListPending(ctx context.Context, before time.Time) ([]domain.ScheduledChange, error) {
	if m.ListPendingFunc != nil {
		return m.ListPendingFunc(ctx, before)
	}
	return nil, nil
}

func (m *MockScheduledChangeRepository) Cancel(ctx context.Context, id uuid.UUID) error {
	if m.CancelFunc != nil {
		return m.CancelFunc(ctx, id)
	}
	return nil
}

func (m *MockScheduledChangeRepository) MarkExecuted(ctx context.Context, id uuid.UUID) error {
	if m.MarkExecutedFunc != nil {
		return m.MarkExecutedFunc(ctx, id)
	}
	return nil
}

func (m *MockScheduledChangeRepository) MarkFailed(ctx context.Context, id uuid.UUID, errorMsg string) error {
	if m.MarkFailedFunc != nil {
		return m.MarkFailedFunc(ctx, id, errorMsg)
	}
	return nil
}

// MockAuditLogRepository implements repository.AuditLogRepository for testing
type MockAuditLogRepository struct {
	CreateFunc        func(ctx context.Context, input domain.CreateAuditLogInput) (*domain.AuditLog, error)
	ListByEntityFunc  func(ctx context.Context, entityType domain.AuditEntityType, entityID uuid.UUID, limit int) ([]domain.AuditLog, error)
	ListByFlagFunc    func(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.AuditLog, error)
	ListByProjectFunc func(ctx context.Context, projectID uuid.UUID, limit int) ([]domain.AuditLog, error)
	ListRecentFunc    func(ctx context.Context, limit int) ([]domain.AuditLog, error)
}

func (m *MockAuditLogRepository) Create(ctx context.Context, input domain.CreateAuditLogInput) (*domain.AuditLog, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, input)
	}
	return &domain.AuditLog{ID: uuid.New()}, nil
}

func (m *MockAuditLogRepository) ListByEntity(ctx context.Context, entityType domain.AuditEntityType, entityID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if m.ListByEntityFunc != nil {
		return m.ListByEntityFunc(ctx, entityType, entityID, limit)
	}
	return []domain.AuditLog{}, nil
}

func (m *MockAuditLogRepository) ListByFlag(ctx context.Context, flagID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if m.ListByFlagFunc != nil {
		return m.ListByFlagFunc(ctx, flagID, limit)
	}
	return []domain.AuditLog{}, nil
}

func (m *MockAuditLogRepository) ListByProject(ctx context.Context, projectID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if m.ListByProjectFunc != nil {
		return m.ListByProjectFunc(ctx, projectID, limit)
	}
	return []domain.AuditLog{}, nil
}

func (m *MockAuditLogRepository) ListRecent(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	if m.ListRecentFunc != nil {
		return m.ListRecentFunc(ctx, limit)
	}
	return []domain.AuditLog{}, nil
}

// MockTransactor implements repository.Transactor for testing
type MockTransactor struct {
	TransactionFunc func(ctx context.Context, fn func(tx repository.DBExecutor) error) error
}

func (m *MockTransactor) Transaction(ctx context.Context, fn func(tx repository.DBExecutor) error) error {
	if m.TransactionFunc != nil {
		return m.TransactionFunc(ctx, fn)
	}
	return fn(nil) // Default: call fn with nil (tests can mock tx if needed)
}

// MockAnalyticsRepository implements repository.AnalyticsRepository for testing
type MockAnalyticsRepository struct {
	UpsertSummaryFunc             func(ctx context.Context, flagID, envID uuid.UUID, periodStart time.Time, periodType domain.PeriodType, evaluations int64, variation string, reason string) error
	BatchUpsertSummariesFunc      func(ctx context.Context, rows []domain.SummaryRow) error
	GetFlagStatsFunc              func(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error)
	GetProjectSummaryFunc         func(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error)
	GetTopFlagsFunc               func(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error)
	GetEvaluationTimeSeriesFunc   func(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error)
	DeleteOldSummariesFunc        func(ctx context.Context, before time.Time) (int64, error)
	AggregateHourlyToDailyFunc    func(ctx context.Context, before time.Time) error
}

func (m *MockAnalyticsRepository) UpsertSummary(ctx context.Context, flagID, envID uuid.UUID, periodStart time.Time, periodType domain.PeriodType, evaluations int64, variation string, reason string) error {
	if m.UpsertSummaryFunc != nil {
		return m.UpsertSummaryFunc(ctx, flagID, envID, periodStart, periodType, evaluations, variation, reason)
	}
	return nil
}

func (m *MockAnalyticsRepository) BatchUpsertSummaries(ctx context.Context, rows []domain.SummaryRow) error {
	if m.BatchUpsertSummariesFunc != nil {
		return m.BatchUpsertSummariesFunc(ctx, rows)
	}
	return nil
}

func (m *MockAnalyticsRepository) GetFlagStats(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time) (*domain.EvaluationStats, error) {
	if m.GetFlagStatsFunc != nil {
		return m.GetFlagStatsFunc(ctx, flagID, envID, startTime, endTime)
	}
	return nil, nil
}

func (m *MockAnalyticsRepository) GetProjectSummary(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time) (*domain.AnalyticsSummary, error) {
	if m.GetProjectSummaryFunc != nil {
		return m.GetProjectSummaryFunc(ctx, projectID, envID, startTime, endTime)
	}
	return nil, nil
}

func (m *MockAnalyticsRepository) GetTopFlags(ctx context.Context, projectID uuid.UUID, envID *uuid.UUID, startTime, endTime time.Time, limit int) ([]domain.FlagUsage, error) {
	if m.GetTopFlagsFunc != nil {
		return m.GetTopFlagsFunc(ctx, projectID, envID, startTime, endTime, limit)
	}
	return nil, nil
}

func (m *MockAnalyticsRepository) GetEvaluationTimeSeries(ctx context.Context, flagID, envID uuid.UUID, startTime, endTime time.Time, granularity domain.PeriodType) ([]domain.TimeSeriesPoint, error) {
	if m.GetEvaluationTimeSeriesFunc != nil {
		return m.GetEvaluationTimeSeriesFunc(ctx, flagID, envID, startTime, endTime, granularity)
	}
	return nil, nil
}

func (m *MockAnalyticsRepository) DeleteOldSummaries(ctx context.Context, before time.Time) (int64, error) {
	if m.DeleteOldSummariesFunc != nil {
		return m.DeleteOldSummariesFunc(ctx, before)
	}
	return 0, nil
}

func (m *MockAnalyticsRepository) AggregateHourlyToDaily(ctx context.Context, before time.Time) error {
	if m.AggregateHourlyToDailyFunc != nil {
		return m.AggregateHourlyToDailyFunc(ctx, before)
	}
	return nil
}
