# Crossplane Provider - Enhanced Fork

> Infrastructure provisioning tool with state management, drift detection, and validation

This is an enhanced fork of a Crossplane-inspired CLI tool that adds critical production features:

## New Features in This Fork

### 🔒 1. State Backup & Restore
Protect your infrastructure state with automated backups:
- Timestamped state snapshots
- One-command restoration
- Disaster recovery support

```bash
provider state backup --dir ./backups
provider state restore --file ./backups/state-backup-20240203-120000.db
provider state list-backups --dir ./backups
```

### 📊 2. Drift Detection  
Detect when infrastructure changes outside of your control:
- Compare desired vs actual state
- Identify manual changes
- Plan corrections automatically

```bash
provider drift detect
provider drift fix
```

### 🔍 3. Config Validation
Catch errors before applying changes:
- HCL syntax validation
- Resource attribute checks
- Dependency validation
- Provider configuration verification

```bash
provider validate -c infrastructure.hcl
```

## Core Features (from original)

- **AWS Provider**: EC2, VPC management
- **Helm Provider**: Chart deployments
- **HCL Configuration**: Familiar syntax
- **SQLite State**: Local database storage
- **CLI Workflow**: plan/apply/destroy

## Why This Fork?

The original implementation lacked production-ready features:
- ❌ No state backup (risky!)
- ❌ No drift detection (blind to changes)
- ❌ No pre-flight validation (errors at apply time)

This fork addresses these pain points with battle-tested solutions used in enterprise infrastructure management.

## Installation

```bash
make build
make install
```

## Usage

```bash
# Validate configuration first
provider validate -c main.hcl

# Create a backup before changes
provider state backup --dir ./backups

# Plan and apply
provider plan -c main.hcl
provider apply -c main.hcl

# Detect drift
provider drift detect

# Restore if needed
provider state restore --file ./backups/state-backup-20240203-120000.db
```

## Example Configuration

```hcl
provider aws {
  region = us-east-1
}

resource aws_vpc main {
  cidr_block = 10.0.0.0/16

  tags = {
    Name        = production-vpc
    Environment = prod
  }
}
```

## Architecture Improvements

| Feature | Original | This Fork |
|---------|---------|-----------|
| State Backup | ❌ | ✅ Automated |
| Drift Detection | ❌ | ✅ Built-in |
| Config Validation | ❌ | ✅ Pre-flight |
| Error Recovery | Manual | Restore command |

## Testing

```bash
go test ./...
```

## Contributing

This fork focuses on production reliability and operational safety. Contributions welcome for:
- Additional validation rules
- More AWS resource types
- Enhanced drift detection
- Backup encryption
- Remote state backends

## License

Apache 2.0 - see LICENSE

## Credits

- Original Crossplane-inspired implementation
- Enhanced with production features by V Rana
- Community feedback and real-world usage patterns
