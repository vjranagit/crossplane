# New Features in This Fork

This document describes the three major features added to this Crossplane-inspired fork.

## 1. State Backup & Restore

### Motivation
Infrastructure state is critical. Loss of state means loss of control over your infrastructure. The original implementation had no backup mechanism, making it risky for production use.

### Implementation
- **Location**: `internal/state/backup.go`
- **Functionality**:
  - Timestamped backups (format: `state-backup-YYYYMMDD-HHMMSS.db`)
  - Safe restore with rollback on failure
  - List available backups
  - Atomic operations to prevent corruption

### Usage
```bash
# Create a backup before risky operations
provider state backup --dir ./backups

# List all backups
provider state list-backups --dir ./backups

# Restore from a specific backup
provider state restore --file ./backups/state-backup-20240203-120000.db
```

### Testing
```bash
go test ./internal/state -v -run TestBackupRestore
```

## 2. Drift Detection

### Motivation
Infrastructure changes happen outside of your configuration tool. Drift detection identifies these changes so you can reconcile them back to your desired state.

### Implementation
- **Location**: `internal/drift/detector.go`
- **Functionality**:
  - Compare state vs actual infrastructure
  - Identify out-of-band changes
  - Generate correction plans
  - Support for all provider types

### Usage
```bash
# Detect drift
provider drift detect

# Fix drift automatically
provider drift fix
```

### How It Works
1. Read desired state from database
2. Query actual state from cloud provider
3. Compare attributes
4. Report differences
5. Optionally generate correction plan

## 3. Config Validation

### Motivation
Catching errors before applying changes saves time and prevents failures. The original implementation would fail during apply with cryptic errors.

### Implementation
- **Location**: `internal/validation/validator.go`
- **Functionality**:
  - HCL syntax validation
  - Resource attribute checks
  - Provider configuration validation
  - Dependency resolution
  - Circular dependency detection

### Usage
```bash
# Validate before apply
provider validate -c infrastructure.hcl
```

### Validation Rules
- **Provider validation**:
  - AWS requires `region`
  - Provider names must be recognized
  
- **Resource validation**:
  - `aws_instance` requires `ami` and `instance_type`
  - `aws_vpc` requires valid `cidr_block`
  - `helm_release` requires `chart` and `name`
  - Resource names must be alphanumeric with hyphens/underscores

- **Dependency validation**:
  - All dependencies must exist
  - No circular dependencies
  - Topological ordering for execution

## Design Decisions

### Why SQLite for Backups?
- File-based backups are simple and portable
- No external dependencies
- Easy to inspect and restore manually if needed
- Copy operations are atomic

### Why Snapshot-based Drift Detection?
- Provides complete state comparison
- Works with any provider
- Can detect complex changes
- Generates actionable reports

### Why Pre-apply Validation?
- Fail-fast principle
- Better user experience
- Prevents partial applies
- Catches most common errors

## Future Enhancements

Potential improvements for each feature:

### Backup & Restore
- [ ] Encrypted backups
- [ ] Remote backup storage (S3, GCS)
- [ ] Automatic backup on apply
- [ ] Retention policies
- [ ] Incremental backups

### Drift Detection
- [ ] Scheduled drift checks
- [ ] Drift alerts/notifications
- [ ] Selective drift ignore rules
- [ ] Drift history tracking
- [ ] Auto-remediation policies

### Validation
- [ ] Custom validation rules
- [ ] Provider-specific validators
- [ ] Cost estimation
- [ ] Security policy checks
- [ ] Compliance validation

## Comparison with Other Tools

| Feature | Original | This Fork | Terraform | Crossplane |
|---------|----------|-----------|-----------|------------|
| State Backup | ❌ | ✅ Manual | ✅ Remote state | ✅ K8s etcd |
| Drift Detection | ❌ | ✅ On-demand | ✅ Refresh | ✅ Continuous |
| Validation | ❌ | ✅ Pre-flight | ✅ Pre-plan | ✅ Admission |
| Complexity | Low | Low | Medium | High |

## References

- [Original fork inspiration](https://github.com/crossplane/crossplane)
- [Terraform state management](https://developer.hashicorp.com/terraform/language/state)
- [Infrastructure drift patterns](https://www.hashicorp.com/blog/detecting-and-managing-drift-with-terraform)
