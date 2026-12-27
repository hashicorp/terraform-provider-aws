# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_context_ontology" "test" {
  region = var.region

  name   = var.rName
  source = <<-EOT
    @prefix owl: <http://www.w3.org/2002/07/owl#> .
    @prefix rdfs: <http://www.w3.org/2000/01/rdf-schema#> .
    @prefix ex: <http://example.com/ontology#> .

    <http://example.com/ontology> a owl:Ontology .

    ex:Customer a owl:Class ;
      rdfs:label "Customer" .
  EOT
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}
