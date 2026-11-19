package web

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/septi0/dockvmap/frontend"
	"github.com/septi0/dockvmap/internal/config"
	"github.com/septi0/dockvmap/internal/ipmatch"
	"github.com/septi0/dockvmap/internal/model"
	"github.com/septi0/dockvmap/internal/service"
)

type imageService interface {
	Create(ctx context.Context, img model.Image, availableTags []string) error
	Delete(ctx context.Context, imageId int64) (bool, error)
	GetByID(ctx context.Context, imageId int64) (*model.Image, error)
	GetTags(ctx context.Context, imageId int64) ([]model.ImageTag, error)
	List(ctx context.Context, filters model.ImageListFilters) ([]model.Image, error)
	Count(ctx context.Context, filters model.ImageListFilters) (int64, error)
	StatusCounts(ctx context.Context) (model.ImageStatusCounts, error)
	StartBackgroundRefresh(imageId int64) (bool, error)
	UpdateTag(ctx context.Context, imageId int64, tag string, source model.TagHistorySource) error
	Rename(ctx context.Context, imageId int64, name string) error
	SetPinned(ctx context.Context, imageId int64, pinned bool) error
	MarkTagsAsSeen(ctx context.Context, imageId int64) (int64, error)
	GetTagHistory(ctx context.Context, imageId int64) ([]model.ImageTagHistory, error)
	ListGroups(ctx context.Context, filters model.ImageGroupListFilters) ([]model.ImageGroup, error)
	CountGroups(ctx context.Context, filters model.ImageGroupListFilters) (int64, error)
	GetGroup(ctx context.Context, groupId int64) (*model.ImageGroup, error)
	CreateGroup(ctx context.Context, input service.ImageGroupInput) (int64, error)
	UpdateGroup(ctx context.Context, groupId int64, input service.ImageGroupInput) error
	DeleteGroup(ctx context.Context, groupId int64) error
	CommonTags(ctx context.Context, imageIDs []int64) ([]model.ImageTag, error)
}

type discoveryService interface {
	Check(ctx context.Context, registry, repository string) (model.TagDiscovery, error)
	Get(ctx context.Context, id int64) (*model.TagDiscovery, error)
	CachedTags(ctx context.Context, registryID int64, repository string) ([]string, bool)
}

type registryService interface {
	Create(ctx context.Context, registry model.Registry) (int64, error)
	UpdateByID(ctx context.Context, registry model.RegistryUpdate) (bool, error)
	DeleteByID(ctx context.Context, registryID int64) (bool, error)
	GetByID(ctx context.Context, registryID int64) (*model.RegistryInfo, error)
	List(ctx context.Context) ([]model.RegistryInfo, error)
	TestConnection(ctx context.Context, host, username, credential string, opts model.RegistryOptions) error
	TestExistingConnection(ctx context.Context, registryID int64, test service.RegistryConnTest) error
}

type eventService interface {
	List(ctx context.Context, filters model.ImageEventListFilters) ([]model.ImageEvent, error)
	Count(ctx context.Context, filters model.ImageEventListFilters) (int64, error)
}

type auditService interface {
	List(ctx context.Context, filters model.AuditLogListFilters) ([]model.AuditLog, error)
	Count(ctx context.Context, filters model.AuditLogListFilters) (int64, error)
}

type userService interface {
	SetupRequired(ctx context.Context) (bool, error)
	Bootstrap(ctx context.Context, username, email, password string) (int64, error)
	UpdatePassword(ctx context.Context, currentPassword, newPassword string) error
	GetProfile(ctx context.Context) (*model.User, error)
	UpdateEmail(ctx context.Context, email string) error
	UpdatePreferences(ctx context.Context, patch model.UserPreferencesUpdate) error
}

type sessionService interface {
	Login(ctx context.Context, username, password string) (token string, expiresAt time.Time, err error)
	Logout(ctx context.Context, token string) error
	Validate(ctx context.Context, token string) (*model.CurrentUser, error)
	ListActive(ctx context.Context) ([]model.Session, error)
	InvalidateSession(ctx context.Context, sessionID int64) error
}

type healthChecker interface {
	Ping(ctx context.Context) error
	SchemaVersion(ctx context.Context) (int, error)
}

type proxyTokenService interface {
	Create(ctx context.Context, label string, canPush bool) (int64, string, error)
	List(ctx context.Context) ([]model.ProxyToken, error)
	Delete(ctx context.Context, id int64) (bool, error)
}

type hostService interface {
	Create(ctx context.Context, name, address string) (int64, error)
	List(ctx context.Context, proxy service.ProxyTarget) ([]model.Host, error)
	ListWithBehind(ctx context.Context, proxy service.ProxyTarget) ([]model.Host, []model.HostContainer, error)
	Get(ctx context.Context, id int64, proxy service.ProxyTarget) (*model.HostDetails, error)
	Update(ctx context.Context, id int64, name, address string) error
	TrustNewAgent(ctx context.Context, id int64) error
	ContainerAction(ctx context.Context, hostID int64, containerID, action string) error
	Delete(ctx context.Context, id int64) error
	ImageContainers(ctx context.Context, imageID int64, proxy service.ProxyTarget) (*model.ImageContainers, error)
	ImageRollouts(ctx context.Context, proxy service.ProxyTarget) ([]model.ImageRollout, error)
}

type internalRegistryService interface {
	Address() string
}

type followerService interface {
	Status(ctx context.Context) (*service.FollowerStatus, error)
	Ready(ctx context.Context, status *service.FollowerStatus) (bool, map[string]string)
}

type replicationService interface {
	Status(ctx context.Context) (*service.ReplicationStatus, error)
	Ready(ctx context.Context) (bool, map[string]string)
	ListTokens(ctx context.Context) ([]model.ReplicationToken, error)
	CreateToken(ctx context.Context, label string) (int64, string, error)
	DeleteToken(ctx context.Context, id int64) (bool, error)
	Followers(ctx context.Context) ([]service.SeenFollower, error)
	RenameFollower(ctx context.Context, id int64, name string) (bool, error)
	RemoveFollower(ctx context.Context, id int64) (bool, error)
}

type registryBrowserService interface {
	Browsable(ctx context.Context) ([]int64, error)
	Repositories(ctx context.Context, registryID int64) (*model.RegistryRepositories, error)
}

type proxyMetricsHistoryReader interface {
	Summary(ctx context.Context) (model.ProxyMetricsSummary, error)
}

type proxyUsageReader interface {
	ApplyToImages(images []model.Image)
	ApplyToTokens(tokens []model.ProxyToken)
}

type cacheUsageReader interface {
	Usage(ctx context.Context) (used int64, max int64, err error)
}

type failureLister interface {
	List(ctx context.Context, filters model.BackgroundFailureListFilters) ([]service.Failure, error)
	LatestDistinct(ctx context.Context, limit int) ([]service.Failure, error)
	Count(ctx context.Context, filters model.BackgroundFailureListFilters) (int64, error)
}

type workerService interface {
	LastRun(ctx context.Context, job string) (time.Time, bool, error)
	Ticks(ctx context.Context) ([]model.WorkerTick, error)
	Catalog() []service.WorkerJobDescriptor
	Trigger(job string) bool
	Running(job string) bool
}

type Web struct {
	images               imageService
	discoveries          discoveryService
	registries           registryService
	events               eventService
	audit                auditService
	users                userService
	sessions             sessionService
	health               healthChecker
	proxyTokens          proxyTokenService
	hosts                hostService
	internalRegistry     internalRegistryService
	registryBrowser      registryBrowserService
	proxyMetricsHistory  proxyMetricsHistoryReader
	proxyUsage           proxyUsageReader
	cacheUsage           cacheUsageReader
	failures             failureLister
	worker               workerService
	replication          replicationService
	follower             followerService
	cfg                  *config.Config
	trustedProxies       ipmatch.Set
	resolvedProxies      []string
	loginRateLimitWindow time.Duration
	version              string
	dataPath             string
	startedAt            time.Time
}

type Dependencies struct {
	Config               *config.Config
	TrustedProxies       ipmatch.Set
	ResolvedProxies      []string
	Images               imageService
	Discoveries          discoveryService
	Registries           registryService
	Events               eventService
	Audit                auditService
	Users                userService
	Sessions             sessionService
	Health               healthChecker
	ProxyTokens          proxyTokenService
	Hosts                hostService
	InternalRegistry     internalRegistryService
	RegistryBrowser      registryBrowserService
	ProxyMetricsHistory  proxyMetricsHistoryReader
	ProxyUsage           proxyUsageReader
	CacheUsage           cacheUsageReader
	Failures             failureLister
	Worker               workerService
	Replication          replicationService
	Follower             followerService
	LoginRateLimitWindow time.Duration
	Version              string
	DataPath             string
}

func New(deps Dependencies) (http.Handler, error) {
	w := &Web{
		images:               deps.Images,
		discoveries:          deps.Discoveries,
		registries:           deps.Registries,
		events:               deps.Events,
		audit:                deps.Audit,
		users:                deps.Users,
		sessions:             deps.Sessions,
		health:               deps.Health,
		proxyTokens:          deps.ProxyTokens,
		hosts:                deps.Hosts,
		internalRegistry:     deps.InternalRegistry,
		registryBrowser:      deps.RegistryBrowser,
		proxyMetricsHistory:  deps.ProxyMetricsHistory,
		proxyUsage:           deps.ProxyUsage,
		cacheUsage:           deps.CacheUsage,
		failures:             deps.Failures,
		worker:               deps.Worker,
		replication:          deps.Replication,
		follower:             deps.Follower,
		cfg:                  deps.Config,
		trustedProxies:       deps.TrustedProxies,
		resolvedProxies:      deps.ResolvedProxies,
		version:              deps.Version,
		loginRateLimitWindow: deps.LoginRateLimitWindow,
		dataPath:             deps.DataPath,
		startedAt:            time.Now().UTC(),
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", w.apiHealth)
	mux.HandleFunc("GET /health/ready", w.apiHealthReady)

	if w.follower != nil {
		mux.HandleFunc("/", w.followerPage)

		return securityHeaders(mux), nil
	}

	apiMux := http.NewServeMux()
	w.registerAPIRoutes(apiMux)

	mux.Handle("/api/", http.StripPrefix("/api", w.withRequestInfo(requireAPIHeader(w.requireAuth(apiMux)))))

	w.registerFrontendRoutes(mux)

	return securityHeaders(mux), nil
}

// a follower has no web UI or API: it serves pulls on its proxy port and is managed on its primary
func (w *Web) followerPage(rw http.ResponseWriter, r *http.Request) {
	status := http.StatusOK

	if r.URL.Path != "/" {
		status = http.StatusNotFound
	}

	rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
	rw.WriteHeader(status)
	fmt.Fprintf(rw, "This DockVMap is a read-only follower of %s. It serves pulls on its proxy port; manage it on the primary.\nIts state is at /health/ready.\n", w.cfg.Follower.Primary)
}

func (w *Web) registerFrontendRoutes(mux *http.ServeMux) {
	static, err := fs.Sub(frontend.FS, "dist")

	if err != nil {
		panic(err)
	}

	fileServer := http.FileServer(http.FS(static))

	mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")

		if _, err := fs.Stat(static, path); err != nil {
			if r.URL.Path == "/" {
				serveSPA(rw, r)
			} else {
				http.NotFound(rw, r)
			}
			return
		}

		if strings.HasPrefix(path, "assets/") {
			rw.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			rw.Header().Set("Cache-Control", "no-cache")
		}

		fileServer.ServeHTTP(rw, r)
	})
}

func serveSPA(w http.ResponseWriter, r *http.Request) {
	data, err := frontend.FS.ReadFile("dist/index.html")

	if err != nil {
		http.Error(w, "frontend unavailable", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")

	_, _ = w.Write(data)
}
