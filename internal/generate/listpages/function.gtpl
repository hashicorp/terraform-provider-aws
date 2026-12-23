func {{ .Name }}Pages(ctx context.Context, conn *{{ .AWSServiceAlias }}.Client, input *{{ .AWSServiceAlias }}.{{ .ParamType }}, fn func(*{{ .AWSServiceAlias }}.{{ .ResultType }}, bool) bool, optFns ...func(*{{ .AWSServiceAlias }}.Options)) error {
	for {
		output, err := conn.{{ .AWSName }}(ctx, input, optFns...)
		if err != nil {
			return smarterr.NewError(err)
		}

		lastPage := aws.ToString(output.{{ .OutputPaginator }}) == ""
		if !fn(output, lastPage) || lastPage {
			break
		}

		input.{{ .InputPaginator }} = output.{{ .OutputPaginator }}
	}
	return nil
}
