// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package manager

import "sigs.k8s.io/controller-runtime/pkg/manager"

type Manager interface {
	Add(runnable manager.Runnable) error
}
