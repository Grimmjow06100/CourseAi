// Package domain holds the validation rules shared by its subpackages. It is
// independent from transport, persistence and AI provider implementations.
//
//   - brief: what the learner wants
//   - requirements: how the brief is collected
//   - course: what the worker produces
//   - job: the computations the worker accepts
//
// The requirements and course packages may import brief. The API owns
// identities, lifecycles and status transitions.
package domain
