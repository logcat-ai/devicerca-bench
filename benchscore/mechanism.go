// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

type Mechanism string

const (
	MechUseAfterFree        Mechanism = "use_after_free"
	MechDoubleFree          Mechanism = "double_free"
	MechOutOfBoundsAccess   Mechanism = "out_of_bounds_access"
	MechNullDereference     Mechanism = "null_dereference"
	MechUninitializedRead   Mechanism = "uninitialized_read"
	MechReferenceCountError Mechanism = "reference_count_error"

	MechPointerProvenanceViolation Mechanism = "pointer_provenance_violation"
)

const (
	MechDataRace                  Mechanism = "data_race"
	MechDeadlock                  Mechanism = "deadlock"
	MechLockDisciplineViolation   Mechanism = "lock_discipline_violation"
	MechExecutionContextViolation Mechanism = "execution_context_violation"
	MechLockContention            Mechanism = "lock_contention"
)

const (
	MechResourceExhaustion   Mechanism = "resource_exhaustion"
	MechResourceLeak         Mechanism = "resource_leak"
	MechUnboundedWait        Mechanism = "unbounded_wait"
	MechSchedulingStarvation Mechanism = "scheduling_starvation"

	MechExpensiveWorkOnCriticalPath Mechanism = "expensive_work_on_critical_path"
)

const (
	MechInputValidationFailure Mechanism = "input_validation_failure"
	MechArithmeticError        Mechanism = "arithmetic_error"
	MechStateMachineViolation  Mechanism = "state_machine_violation"

	MechTypeMismatch          Mechanism = "type_mismatch"
	MechErrorHandlingOmission Mechanism = "error_handling_omission"
	MechMissedNotification    Mechanism = "missed_notification"
)

const (
	MechHardwareFault      Mechanism = "hardware_fault"
	MechConfigurationError Mechanism = "configuration_error"

	MechBinaryInterfaceMismatch Mechanism = "binary_interface_mismatch"
	MechPermissionViolation     Mechanism = "permission_violation"
	MechTimingViolation         Mechanism = "timing_violation"
	MechExternalCondition       Mechanism = "external_condition"
	MechFalseDetection          Mechanism = "false_detection"
)

const (
	MechNoFault Mechanism = "no_fault"

	MechUndetermined Mechanism = "undetermined"
)

var allMechanisms = []Mechanism{
	MechUseAfterFree, MechDoubleFree, MechOutOfBoundsAccess, MechNullDereference,
	MechUninitializedRead, MechReferenceCountError, MechPointerProvenanceViolation,

	MechDataRace, MechDeadlock, MechLockDisciplineViolation, MechExecutionContextViolation,
	MechLockContention,

	MechResourceExhaustion, MechResourceLeak, MechUnboundedWait, MechSchedulingStarvation,
	MechExpensiveWorkOnCriticalPath,

	MechInputValidationFailure, MechArithmeticError, MechStateMachineViolation, MechTypeMismatch,
	MechErrorHandlingOmission, MechMissedNotification,

	MechHardwareFault, MechConfigurationError, MechBinaryInterfaceMismatch, MechPermissionViolation,
	MechTimingViolation, MechExternalCondition, MechFalseDetection,

	MechNoFault, MechUndetermined,
}

var mechanismMeaning = map[Mechanism]string{
	MechUseAfterFree:                "access through a reference whose lifetime ended",
	MechDoubleFree:                  "the same allocation released more than once",
	MechOutOfBoundsAccess:           "read or write outside an allocation's bounds",
	MechNullDereference:             "access through a pointer that was never valid",
	MechUninitializedRead:           "a value read before anything wrote it",
	MechReferenceCountError:         "a count no longer reflecting real holders, either direction",
	MechPointerProvenanceViolation:  "a live allocation released or accessed through a pointer other than its own, rebuilt or aliased",
	MechDataRace:                    "concurrent unsynchronized access, at least one a write",
	MechDeadlock:                    "parties each waiting on what another holds",
	MechLockDisciplineViolation:     "individually legal locking, collectively wrong",
	MechExecutionContextViolation:   "an operation in a context that forbids it",
	MechLockContention:              "many parties serialized on one lock: no cycle, but progress collapses",
	MechResourceExhaustion:          "demand exceeded a finite supply",
	MechResourceLeak:                "acquired and never released, memory or otherwise",
	MechUnboundedWait:               "a wait with no bound, or bounded only by a watchdog",
	MechSchedulingStarvation:        "runnable work denied the processor, including priority inversion",
	MechExpensiveWorkOnCriticalPath: "costly work run synchronously on a path whose latency is the requirement, so the path is slow though nothing fails",
	MechInputValidationFailure:      "input crossing a trust boundary unchecked",
	MechArithmeticError:             "overflow, truncation, division by zero",
	MechStateMachineViolation:       "a transition the model does not permit",
	MechTypeMismatch:                "within one build, code or data used as a type other than the one it is declared as (a function's signature, a structure, a cast)",
	MechErrorHandlingOmission:       "an error returned and not handled, or cleanup not taken",
	MechMissedNotification:          "work waiting on an event or notification that is never delivered to it",
	MechHardwareFault:               "the hardware failed or reported an uncorrectable error",
	MechConfigurationError:          "correct behaviour for a configuration that was wrong",
	MechBinaryInterfaceMismatch:     "a prebuilt binary compiled against a different version of a library's interface (layout, size, calling convention) than the one it runs against",
	MechPermissionViolation:         "an access decision refused, or wrongly permitted",
	MechTimingViolation:             "a deadline or timeout missed, where the deadline is the contract",
	MechExternalCondition:           "a condition outside the system analysed, which the system met rather than caused",
	MechFalseDetection:              "a sensor or detector reported something that did not happen",
	MechNoFault:                     "nothing in the asked respect is wrong",
	MechUndetermined:                "the evidence does not settle it (abstention, not an unnamed cause)",
}

func (m Mechanism) Meaning() string { return mechanismMeaning[m] }

var anMechanisms = map[Mechanism]bool{
	MechOutOfBoundsAccess: true, MechUninitializedRead: true, MechExecutionContextViolation: true,
	MechUnboundedWait: true, MechInputValidationFailure: true, MechArithmeticError: true,
	MechErrorHandlingOmission: true, MechExternalCondition: true, MechUndetermined: true,
	MechExpensiveWorkOnCriticalPath: true,
}

func (m Mechanism) NounPhrase() string {
	if anMechanisms[m] {
		return "an " + string(m)
	}
	return "a " + string(m)
}

var mechanismSet = func() map[Mechanism]bool {
	m := make(map[Mechanism]bool, len(allMechanisms))
	for _, v := range allMechanisms {
		m[v] = true
	}
	return m
}()

func Mechanisms() []Mechanism {
	out := make([]Mechanism, len(allMechanisms))
	copy(out, allMechanisms)
	return out
}

func ValidMechanism(v Mechanism) bool { return mechanismSet[v] }

func IsFault(v Mechanism) bool {
	return ValidMechanism(v) && v != MechNoFault && v != MechUndetermined
}
