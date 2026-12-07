// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

var (
	ResourceProxy            = newProxyResource
	ResourceProxyCertificate = newProxyCertificateResource

	FindCertificateAssociationByTwoPartKey = findCertificateAssociationByTwoPartKey
	FindProxyByARN                         = findProxyByARN
	ResNameProxy                           = resNameProxy
	ResNameProxyCertificate                = resNameProxyCertificate
)
