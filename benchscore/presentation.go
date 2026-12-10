// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"maps"
	"slices"
)

var symptomPresentation = map[string][]Mechanism{
	"interconnect_fault": {MechHardwareFault, MechConfigurationError, MechOutOfBoundsAccess, MechPermissionViolation},
	"kernel_panic":       {MechErrorHandlingOmission, MechHardwareFault, MechResourceExhaustion, MechStateMachineViolation},
	"kernel_bug_oops":    {MechNullDereference, MechUseAfterFree, MechOutOfBoundsAccess, MechStateMachineViolation, MechTypeMismatch},
	"memory_corruption":  {MechUseAfterFree, MechOutOfBoundsAccess, MechDoubleFree, MechDataRace, MechPointerProvenanceViolation, MechBinaryInterfaceMismatch},
	"watchdog_bite":      {MechDeadlock, MechUnboundedWait, MechSchedulingStarvation, MechLockDisciplineViolation, MechFalseDetection, MechExpensiveWorkOnCriticalPath},
	"lockup_stall":       {MechDeadlock, MechUnboundedWait, MechSchedulingStarvation, MechLockDisciplineViolation, MechLockContention},
	"hung_task":          {MechUnboundedWait, MechDeadlock, MechResourceExhaustion, MechLockDisciplineViolation, MechLockContention, MechMissedNotification},
	"subsystem_crash":    {MechStateMachineViolation, MechHardwareFault, MechTimingViolation, MechErrorHandlingOmission},
	"oom":                {MechResourceExhaustion, MechResourceLeak},
	"thermal":            {MechHardwareFault, MechConfigurationError, MechExternalCondition},
	"hardware_fault":     {MechHardwareFault},
	"secure_world_fatal": {MechPermissionViolation, MechStateMachineViolation, MechInputValidationFailure, MechHardwareFault},
}

var censusPresentation = map[string][]Mechanism{
	"rcu-stall":           {MechUnboundedWait, MechDeadlock, MechSchedulingStarvation, MechLockDisciplineViolation, MechLockContention},
	"hung-task":           {MechUnboundedWait, MechDeadlock, MechResourceExhaustion, MechLockDisciplineViolation, MechLockContention, MechMissedNotification},
	"netdev-leak":         {MechResourceLeak, MechReferenceCountError},
	"page-fault":          {MechNullDereference, MechUseAfterFree, MechOutOfBoundsAccess, MechUninitializedRead},
	"atomic-sleep":        {MechExecutionContextViolation},
	"list-corruption":     {MechUseAfterFree, MechOutOfBoundsAccess, MechDataRace, MechDoubleFree},
	"soft-lockup":         {MechUnboundedWait, MechDeadlock, MechSchedulingStarvation, MechLockContention, MechExpensiveWorkOnCriticalPath},
	"usercopy":            {MechInputValidationFailure, MechOutOfBoundsAccess},
	"stack-overflow":      {MechOutOfBoundsAccess, MechResourceExhaustion},
	"smp-misuse":          {MechExecutionContextViolation},
	"memory-safety":       {MechUseAfterFree, MechOutOfBoundsAccess, MechDoubleFree, MechUninitializedRead, MechPointerProvenanceViolation, MechBinaryInterfaceMismatch},
	"uninit-memory":       {MechUninitializedRead},
	"data-race":           {MechDataRace},
	"undefined-behaviour": {MechArithmeticError, MechOutOfBoundsAccess, MechNullDereference, MechTypeMismatch},
	"gpf":                 {MechNullDereference, MechUseAfterFree, MechOutOfBoundsAccess},
	"kernel-bug":          {MechStateMachineViolation, MechErrorHandlingOmission, MechReferenceCountError, MechLockDisciplineViolation, MechTypeMismatch},
	"panic":               {MechErrorHandlingOmission, MechHardwareFault, MechResourceExhaustion, MechStateMachineViolation},
	"deadlock":            {MechDeadlock, MechLockDisciplineViolation},
	"lock-state":          {MechLockDisciplineViolation, MechDataRace, MechExecutionContextViolation},
	"memleak":             {MechResourceLeak, MechReferenceCountError},
	"divide-error":        {MechArithmeticError},
	"warning":             {MechErrorHandlingOmission, MechStateMachineViolation, MechReferenceCountError, MechInputValidationFailure},
}

type Plausibility string

const (
	PlausibilityUnknown Plausibility = ""

	PlausibilityExpected Plausibility = "expected"

	PlausibilityUnexpected Plausibility = "unexpected"
)

func SymptomPlausibility(class string, mech Mechanism) Plausibility {
	return plausibility(symptomPresentation, class, mech)
}

func CensusPlausibility(class string, mech Mechanism) Plausibility {
	return plausibility(censusPresentation, class, mech)
}

func plausibility(m map[string][]Mechanism, class string, mech Mechanism) Plausibility {
	set, ok := m[class]
	if !ok {
		return PlausibilityUnknown
	}
	for _, v := range set {
		if v == mech {
			return PlausibilityExpected
		}
	}
	return PlausibilityUnexpected
}

func SymptomClasses() []string { return slices.Sorted(maps.Keys(symptomPresentation)) }

func CensusClasses() []string { return slices.Sorted(maps.Keys(censusPresentation)) }

func MechanismsForSymptom(class string) ([]Mechanism, bool) {
	return copyMechanisms(symptomPresentation, class)
}

func MechanismsForCensus(class string) ([]Mechanism, bool) {
	return copyMechanisms(censusPresentation, class)
}

func copyMechanisms(m map[string][]Mechanism, class string) ([]Mechanism, bool) {
	set, ok := m[class]
	if !ok {
		return nil, false
	}
	return slices.Clone(set), true
}
