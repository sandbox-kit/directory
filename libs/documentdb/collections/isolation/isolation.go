package isolation

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CollectionName is the MongoDB collection for isolation documents.
const CollectionName = "isolations"

// BoundaryType classifies the isolation mechanism enforced for a service.
type BoundaryType string

const (
	BoundaryHardwareVM          BoundaryType = "hardware_vm"
	BoundaryVMWrappedOCI        BoundaryType = "vm_wrapped_oci"
	BoundaryUserspaceKernel     BoundaryType = "userspace_kernel"
	BoundaryNamespaceContainer  BoundaryType = "namespace_container"
	BoundaryWasmCapability      BoundaryType = "wasm_capability"
	BoundaryRuntimeIsolate      BoundaryType = "runtime_isolate"
	BoundaryBrowserProcess      BoundaryType = "browser_process"
	BoundaryConfidentialCompute BoundaryType = "confidential_compute"
	BoundaryNetworkPolicy       BoundaryType = "network_policy"
	BoundaryStoragePolicy       BoundaryType = "storage_policy"
	BoundaryOSSandbox           BoundaryType = "os_sandbox"
	BoundaryUnikernel           BoundaryType = "unikernel"
	BoundaryBareMetal           BoundaryType = "bare_metal"
	BoundaryProprietary         BoundaryType = "proprietary"
)

// Layer identifies the stack layer where isolation is applied.
type Layer string

const (
	LayerCompute Layer = "compute"
	LayerKernel  Layer = "kernel"
	LayerRuntime Layer = "runtime"
	LayerProcess Layer = "process"
	LayerBrowser Layer = "browser"
	LayerNetwork    Layer = "network"
	LayerStorage    Layer = "storage"
	LayerFilesystem Layer = "filesystem"
)

// Isolation is a fixed catalog row for an isolation mechanism (isolations.slug = isolation_tags.id).
// Services reference one isolation via services.isolation_id; use separate services when a vendor
// ships multiple isolation products (e.g. Firecracker vs gVisor).
// Collection validator and indexes are applied by libs/documentdb/migrations.
type Isolation struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name             string             `bson:"name" json:"name"`
	Slug             string             `bson:"slug" json:"slug"`
	Summary          string             `bson:"summary" json:"summary"`
	BoundaryTypes    []BoundaryType     `bson:"boundary_types" json:"boundary_types"`
	Layers           []Layer            `bson:"layers" json:"layers"`
	GuestKernel      bool               `bson:"guest_kernel" json:"guest_kernel"`
	HardwareEnforced bool               `bson:"hardware_enforced" json:"hardware_enforced"`
	CreatedAt        time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time          `bson:"updated_at" json:"updated_at"`
}

// Collection provides typed access to the isolations collection.
type Collection struct {
	coll *mongo.Collection
}

// New returns a handle for the isolations collection on db.
func New(db *mongo.Database) *Collection {
	return &Collection{coll: db.Collection(CollectionName)}
}

// Raw exposes the underlying driver collection for advanced queries.
func (c *Collection) Raw() *mongo.Collection {
	return c.coll
}
