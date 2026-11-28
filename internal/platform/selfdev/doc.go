// Package selfdev builds, switches and supervises local Reasonix builds the
// agent produces from its own source tree. A running binary is never replaced:
// builds live in versioned directories and a pointer names the active one.
package selfdev
