resource "aws_context_ontology" "test" {
{{- template "region" }}
  name   = var.rName
  source = <<-EOT
    @prefix owl: <http://www.w3.org/2002/07/owl#> .
    @prefix rdfs: <http://www.w3.org/2000/01/rdf-schema#> .
    @prefix ex: <http://example.com/ontology#> .

    <http://example.com/ontology> a owl:Ontology .

    ex:Customer a owl:Class ;
      rdfs:label "Customer" .
  EOT

{{- template "tags" . }}
}
