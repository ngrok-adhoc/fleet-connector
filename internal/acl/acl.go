// Package acl restricts the service's data directory (config.yaml with its
// authtoken, logs, the self-update marker) to the accounts the service and
// its administrators run as.
//
// On Windows the directory otherwise inherits %ProgramData%'s ACL, which
// lets BUILTIN\Users read files and create files and folders inside it —
// so any local user could read the authtoken, or plant files where a
// LocalSystem service writes and rotates logs. RestrictDir replaces that
// with a protected ACL (no inheritance from the parent) granting full
// control to SYSTEM and Administrators only, inherited by everything
// inside, and propagates it to files and folders that already exist.
package acl
