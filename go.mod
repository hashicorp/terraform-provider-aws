module github.com/hashicorp/terraform-provider-aws

go 1.27.4

// Disable post-quantum X25519MLKEM768 key exchange mechanism
// This causes errors with AWS Network Firewall
godebug tlsmlkem=0

require (
	github.com/ProtonMail/go-crypto v1.5.2
	github.com/YakDriver/go-version v0.2.0
	github.com/YakDriver/regexache v0.26.0
	github.com/YakDriver/smarterr v0.10.0
	github.com/aws/aws-sdk-go-v2 v1.49.0
	github.com/aws/aws-sdk-go-v2/config v1.33.26
	github.com/aws/aws-sdk-go-v2/credentials v1.21.7
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.12
	github.com/aws/aws-sdk-go-v2/feature/s3/manager v1.23.34
	github.com/aws/aws-sdk-go-v2/service/accessanalyzer v1.57.15
	github.com/aws/aws-sdk-go-v2/service/account v1.42.14
	github.com/aws/aws-sdk-go-v2/service/accountaccess v1.6.15
	github.com/aws/aws-sdk-go-v2/service/acm v1.53.1
	github.com/aws/aws-sdk-go-v2/service/acmpca v1.58.0
	github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol v1.12.0
	github.com/aws/aws-sdk-go-v2/service/amp v1.55.8
	github.com/aws/aws-sdk-go-v2/service/amplify v1.49.10
	github.com/aws/aws-sdk-go-v2/service/apigateway v1.53.3
	github.com/aws/aws-sdk-go-v2/service/apigatewayv2 v1.46.12
	github.com/aws/aws-sdk-go-v2/service/appconfig v1.54.15
	github.com/aws/aws-sdk-go-v2/service/appfabric v1.28.12
	github.com/aws/aws-sdk-go-v2/service/appflow v1.61.15
	github.com/aws/aws-sdk-go-v2/service/appintegrations v1.53.5
	github.com/aws/aws-sdk-go-v2/service/applicationautoscaling v1.51.15
	github.com/aws/aws-sdk-go-v2/service/applicationinsights v1.44.15
	github.com/aws/aws-sdk-go-v2/service/applicationsignals v1.34.12
	github.com/aws/aws-sdk-go-v2/service/appmesh v1.44.15
	github.com/aws/aws-sdk-go-v2/service/apprunner v1.48.15
	github.com/aws/aws-sdk-go-v2/service/appstream v1.76.3
	github.com/aws/aws-sdk-go-v2/service/appsync v1.62.15
	github.com/aws/aws-sdk-go-v2/service/arcregionswitch v1.23.3
	github.com/aws/aws-sdk-go-v2/service/arczonalshift v1.34.12
	github.com/aws/aws-sdk-go-v2/service/athena v1.69.0
	github.com/aws/aws-sdk-go-v2/service/auditmanager v1.55.15
	github.com/aws/aws-sdk-go-v2/service/autoscaling v1.82.3
	github.com/aws/aws-sdk-go-v2/service/autoscalingplans v1.39.15
	github.com/aws/aws-sdk-go-v2/service/backup v1.72.1
	github.com/aws/aws-sdk-go-v2/service/batch v1.79.4
	github.com/aws/aws-sdk-go-v2/service/bcmdataexports v1.25.15
	github.com/aws/aws-sdk-go-v2/service/bedrock v1.75.3
	github.com/aws/aws-sdk-go-v2/service/bedrockagent v1.71.0
	github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol v1.86.0
	github.com/aws/aws-sdk-go-v2/service/bedrockdataautomation v1.25.9
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.64.3
	github.com/aws/aws-sdk-go-v2/service/billing v1.24.3
	github.com/aws/aws-sdk-go-v2/service/budgets v1.54.0
	github.com/aws/aws-sdk-go-v2/service/chatbot v1.24.9
	github.com/aws/aws-sdk-go-v2/service/chime v1.50.15
	github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines v1.35.15
	github.com/aws/aws-sdk-go-v2/service/chimesdkvoice v1.38.15
	github.com/aws/aws-sdk-go-v2/service/cleanrooms v1.61.3
	github.com/aws/aws-sdk-go-v2/service/cloud9 v1.42.15
	github.com/aws/aws-sdk-go-v2/service/cloudcontrol v1.38.15
	github.com/aws/aws-sdk-go-v2/service/cloudformation v1.87.1
	github.com/aws/aws-sdk-go-v2/service/cloudfront v1.78.3
	github.com/aws/aws-sdk-go-v2/service/cloudfrontkeyvaluestore v1.23.3
	github.com/aws/aws-sdk-go-v2/service/cloudhsmv2 v1.44.3
	github.com/aws/aws-sdk-go-v2/service/cloudsearch v1.41.3
	github.com/aws/aws-sdk-go-v2/service/cloudtrail v1.65.15
	github.com/aws/aws-sdk-go-v2/service/cloudwatch v1.77.1
	github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs v1.92.5
	github.com/aws/aws-sdk-go-v2/service/cloudwatchomni v1.6.1
	github.com/aws/aws-sdk-go-v2/service/codeartifact v1.48.9
	github.com/aws/aws-sdk-go-v2/service/codebuild v1.79.3
	github.com/aws/aws-sdk-go-v2/service/codecatalyst v1.30.9
	github.com/aws/aws-sdk-go-v2/service/codecommit v1.44.10
	github.com/aws/aws-sdk-go-v2/service/codeconnections v1.22.3
	github.com/aws/aws-sdk-go-v2/service/codedeploy v1.47.3
	github.com/aws/aws-sdk-go-v2/service/codeguruprofiler v1.38.15
	github.com/aws/aws-sdk-go-v2/service/codegurureviewer v1.43.15
	github.com/aws/aws-sdk-go-v2/service/codepipeline v1.57.3
	github.com/aws/aws-sdk-go-v2/service/codestarconnections v1.44.16
	github.com/aws/aws-sdk-go-v2/service/codestarnotifications v1.42.9
	github.com/aws/aws-sdk-go-v2/service/cognitoidentity v1.42.15
	github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider v1.80.3
	github.com/aws/aws-sdk-go-v2/service/comprehend v1.50.3
	github.com/aws/aws-sdk-go-v2/service/computeoptimizer v1.63.0
	github.com/aws/aws-sdk-go-v2/service/configservice v1.76.3
	github.com/aws/aws-sdk-go-v2/service/connect v1.220.1
	github.com/aws/aws-sdk-go-v2/service/connectcases v1.54.3
	github.com/aws/aws-sdk-go-v2/service/continuum v1.1.0
	github.com/aws/aws-sdk-go-v2/service/controltower v1.39.3
	github.com/aws/aws-sdk-go-v2/service/costandusagereportservice v1.43.15
	github.com/aws/aws-sdk-go-v2/service/costexplorer v1.76.0
	github.com/aws/aws-sdk-go-v2/service/costoptimizationhub v1.35.12
	github.com/aws/aws-sdk-go-v2/service/customerprofiles v1.76.1
	github.com/aws/aws-sdk-go-v2/service/databasemigrationservice v1.75.12
	github.com/aws/aws-sdk-go-v2/service/databrew v1.50.9
	github.com/aws/aws-sdk-go-v2/service/dataexchange v1.50.15
	github.com/aws/aws-sdk-go-v2/service/datapipeline v1.42.12
	github.com/aws/aws-sdk-go-v2/service/datasync v1.70.3
	github.com/aws/aws-sdk-go-v2/service/datazone v1.85.3
	github.com/aws/aws-sdk-go-v2/service/dax v1.38.18
	github.com/aws/aws-sdk-go-v2/service/detective v1.47.15
	github.com/aws/aws-sdk-go-v2/service/devicefarm v1.54.3
	github.com/aws/aws-sdk-go-v2/service/devopsagent v1.26.0
	github.com/aws/aws-sdk-go-v2/service/devopsguru v1.50.9
	github.com/aws/aws-sdk-go-v2/service/directconnect v1.56.3
	github.com/aws/aws-sdk-go-v2/service/directoryservice v1.48.3
	github.com/aws/aws-sdk-go-v2/service/directoryservicedata v1.17.9
	github.com/aws/aws-sdk-go-v2/service/dlm v1.46.0
	github.com/aws/aws-sdk-go-v2/service/docdb v1.59.4
	github.com/aws/aws-sdk-go-v2/service/docdbelastic v1.30.9
	github.com/aws/aws-sdk-go-v2/service/drs v1.52.0
	github.com/aws/aws-sdk-go-v2/service/dsql v1.23.3
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.74.4
	github.com/aws/aws-sdk-go-v2/service/ec2 v1.352.0
	github.com/aws/aws-sdk-go-v2/service/ecr v1.70.1
	github.com/aws/aws-sdk-go-v2/service/ecrpublic v1.48.1
	github.com/aws/aws-sdk-go-v2/service/ecs v1.106.3
	github.com/aws/aws-sdk-go-v2/service/efs v1.52.1
	github.com/aws/aws-sdk-go-v2/service/eks v1.106.0
	github.com/aws/aws-sdk-go-v2/service/elasticache v1.66.3
	github.com/aws/aws-sdk-go-v2/service/elasticbeanstalk v1.45.3
	github.com/aws/aws-sdk-go-v2/service/elasticloadbalancing v1.42.3
	github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 v1.65.3
	github.com/aws/aws-sdk-go-v2/service/elasticsearchservice v1.53.1
	github.com/aws/aws-sdk-go-v2/service/elastictranscoder v1.33.0
	github.com/aws/aws-sdk-go-v2/service/emr v1.72.1
	github.com/aws/aws-sdk-go-v2/service/emrcontainers v1.54.1
	github.com/aws/aws-sdk-go-v2/service/emrserverless v1.53.3
	github.com/aws/aws-sdk-go-v2/service/eventbridge v1.55.14
	github.com/aws/aws-sdk-go-v2/service/eventbridgev2 v1.1.3
	github.com/aws/aws-sdk-go-v2/service/evidently v1.30.0
	github.com/aws/aws-sdk-go-v2/service/evs v1.25.4
	github.com/aws/aws-sdk-go-v2/service/finspace v1.42.0
	github.com/aws/aws-sdk-go-v2/service/firehose v1.52.15
	github.com/aws/aws-sdk-go-v2/service/fis v1.46.15
	github.com/aws/aws-sdk-go-v2/service/fms v1.54.12
	github.com/aws/aws-sdk-go-v2/service/fsx v1.76.3
	github.com/aws/aws-sdk-go-v2/service/gamelift v1.69.3
	github.com/aws/aws-sdk-go-v2/service/glacier v1.41.15
	github.com/aws/aws-sdk-go-v2/service/globalaccelerator v1.45.15
	github.com/aws/aws-sdk-go-v2/service/glue v1.178.1
	github.com/aws/aws-sdk-go-v2/service/grafana v1.45.10
	github.com/aws/aws-sdk-go-v2/service/greengrass v1.41.15
	github.com/aws/aws-sdk-go-v2/service/groundstation v1.51.15
	github.com/aws/aws-sdk-go-v2/service/guardduty v1.102.3
	github.com/aws/aws-sdk-go-v2/service/healthlake v1.54.10
	github.com/aws/aws-sdk-go-v2/service/iam v1.69.0
	github.com/aws/aws-sdk-go-v2/service/identitystore v1.50.3
	github.com/aws/aws-sdk-go-v2/service/imagebuilder v1.70.3
	github.com/aws/aws-sdk-go-v2/service/inspector v1.39.15
	github.com/aws/aws-sdk-go-v2/service/inspector2 v1.65.3
	github.com/aws/aws-sdk-go-v2/service/interconnect v1.9.15
	github.com/aws/aws-sdk-go-v2/service/internetmonitor v1.35.15
	github.com/aws/aws-sdk-go-v2/service/invoicing v1.24.12
	github.com/aws/aws-sdk-go-v2/service/iot v1.84.15
	github.com/aws/aws-sdk-go-v2/service/ivs v1.63.8
	github.com/aws/aws-sdk-go-v2/service/ivschat v1.31.9
	github.com/aws/aws-sdk-go-v2/service/kafka v1.66.3
	github.com/aws/aws-sdk-go-v2/service/kafkaconnect v1.42.8
	github.com/aws/aws-sdk-go-v2/service/kendra v1.69.15
	github.com/aws/aws-sdk-go-v2/service/keyspaces v1.37.12
	github.com/aws/aws-sdk-go-v2/service/kinesis v1.58.3
	github.com/aws/aws-sdk-go-v2/service/kinesisanalytics v1.39.15
	github.com/aws/aws-sdk-go-v2/service/kinesisanalyticsv2 v1.48.3
	github.com/aws/aws-sdk-go-v2/service/kinesisvideo v1.43.9
	github.com/aws/aws-sdk-go-v2/service/kms v1.63.3
	github.com/aws/aws-sdk-go-v2/service/lakeformation v1.60.0
	github.com/aws/aws-sdk-go-v2/service/lambda v1.118.3
	github.com/aws/aws-sdk-go-v2/service/lambdacore v1.14.3
	github.com/aws/aws-sdk-go-v2/service/lambdamicrovms v1.13.3
	github.com/aws/aws-sdk-go-v2/service/lambdaweb v1.2.12
	github.com/aws/aws-sdk-go-v2/service/launchwizard v1.24.8
	github.com/aws/aws-sdk-go-v2/service/lexmodelbuildingservice v1.44.8
	github.com/aws/aws-sdk-go-v2/service/lexmodelsv2 v1.72.10
	github.com/aws/aws-sdk-go-v2/service/licensemanager v1.48.8
	github.com/aws/aws-sdk-go-v2/service/lightsail v1.72.3
	github.com/aws/aws-sdk-go-v2/service/location v1.60.8
	github.com/aws/aws-sdk-go-v2/service/m2 v1.35.15
	github.com/aws/aws-sdk-go-v2/service/macie2 v1.60.8
	github.com/aws/aws-sdk-go-v2/service/mailmanager v1.27.15
	github.com/aws/aws-sdk-go-v2/service/mediaconnect v1.64.3
	github.com/aws/aws-sdk-go-v2/service/mediaconvert v1.109.3
	github.com/aws/aws-sdk-go-v2/service/medialive v1.117.3
	github.com/aws/aws-sdk-go-v2/service/mediapackage v1.48.15
	github.com/aws/aws-sdk-go-v2/service/mediapackagev2 v1.53.3
	github.com/aws/aws-sdk-go-v2/service/mediapackagevod v1.48.15
	github.com/aws/aws-sdk-go-v2/service/mediastore v1.38.15
	github.com/aws/aws-sdk-go-v2/service/memorydb v1.43.3
	github.com/aws/aws-sdk-go-v2/service/mgn v1.59.0
	github.com/aws/aws-sdk-go-v2/service/mpa v1.16.8
	github.com/aws/aws-sdk-go-v2/service/mq v1.45.15
	github.com/aws/aws-sdk-go-v2/service/mwaa v1.50.3
	github.com/aws/aws-sdk-go-v2/service/mwaaserverless v1.16.1
	github.com/aws/aws-sdk-go-v2/service/neptune v1.55.3
	github.com/aws/aws-sdk-go-v2/service/neptunegraph v1.32.1
	github.com/aws/aws-sdk-go-v2/service/networkfirewall v1.82.3
	github.com/aws/aws-sdk-go-v2/service/networkflowmonitor v1.21.3
	github.com/aws/aws-sdk-go-v2/service/networkmanager v1.55.0
	github.com/aws/aws-sdk-go-v2/service/networkmonitor v1.22.8
	github.com/aws/aws-sdk-go-v2/service/networksecuritymanager v1.1.3
	github.com/aws/aws-sdk-go-v2/service/notifications v1.17.15
	github.com/aws/aws-sdk-go-v2/service/notificationscontacts v1.14.15
	github.com/aws/aws-sdk-go-v2/service/oam v1.32.8
	github.com/aws/aws-sdk-go-v2/service/observabilityadmin v1.35.3
	github.com/aws/aws-sdk-go-v2/service/odb v1.29.3
	github.com/aws/aws-sdk-go-v2/service/opensearch v1.89.1
	github.com/aws/aws-sdk-go-v2/service/opensearchserverless v1.41.10
	github.com/aws/aws-sdk-go-v2/service/organizations v1.63.3
	github.com/aws/aws-sdk-go-v2/service/osis v1.30.8
	github.com/aws/aws-sdk-go-v2/service/outposts v1.74.16
	github.com/aws/aws-sdk-go-v2/service/paymentcryptography v1.39.15
	github.com/aws/aws-sdk-go-v2/service/pcaconnectorad v1.24.8
	github.com/aws/aws-sdk-go-v2/service/pcs v1.35.3
	github.com/aws/aws-sdk-go-v2/service/pinpoint v1.48.15
	github.com/aws/aws-sdk-go-v2/service/pinpointsmsvoicev2 v1.42.11
	github.com/aws/aws-sdk-go-v2/service/pipes v1.32.15
	github.com/aws/aws-sdk-go-v2/service/polly v1.69.3
	github.com/aws/aws-sdk-go-v2/service/pricing v1.51.9
	github.com/aws/aws-sdk-go-v2/service/pricingplanmanager v1.5.15
	github.com/aws/aws-sdk-go-v2/service/qbusiness v1.43.8
	github.com/aws/aws-sdk-go-v2/service/qldb v1.32.2
	github.com/aws/aws-sdk-go-v2/service/quicksight v1.141.1
	github.com/aws/aws-sdk-go-v2/service/ram v1.46.4
	github.com/aws/aws-sdk-go-v2/service/rbin v1.36.8
	github.com/aws/aws-sdk-go-v2/service/rds v1.136.0
	github.com/aws/aws-sdk-go-v2/service/rdsdata v1.41.8
	github.com/aws/aws-sdk-go-v2/service/redshift v1.73.1
	github.com/aws/aws-sdk-go-v2/service/redshiftdata v1.52.9
	github.com/aws/aws-sdk-go-v2/service/redshiftserverless v1.48.0
	github.com/aws/aws-sdk-go-v2/service/rekognition v1.62.9
	github.com/aws/aws-sdk-go-v2/service/resiliencehub v1.44.15
	github.com/aws/aws-sdk-go-v2/service/resiliencehubv2 v1.14.3
	github.com/aws/aws-sdk-go-v2/service/resourceexplorer2 v1.33.15
	github.com/aws/aws-sdk-go-v2/service/resourcegroups v1.42.15
	github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi v1.42.3
	github.com/aws/aws-sdk-go-v2/service/rolesanywhere v1.35.3
	github.com/aws/aws-sdk-go-v2/service/route53 v1.73.3
	github.com/aws/aws-sdk-go-v2/service/route53domains v1.47.3
	github.com/aws/aws-sdk-go-v2/service/route53globalresolver v1.13.3
	github.com/aws/aws-sdk-go-v2/service/route53profiles v1.19.3
	github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig v1.41.8
	github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness v1.35.8
	github.com/aws/aws-sdk-go-v2/service/route53resolver v1.55.3
	github.com/aws/aws-sdk-go-v2/service/rum v1.40.3
	github.com/aws/aws-sdk-go-v2/service/s3 v1.117.1
	github.com/aws/aws-sdk-go-v2/service/s3control v1.82.1
	github.com/aws/aws-sdk-go-v2/service/s3files v1.11.1
	github.com/aws/aws-sdk-go-v2/service/s3outposts v1.43.8
	github.com/aws/aws-sdk-go-v2/service/s3tables v1.28.1
	github.com/aws/aws-sdk-go-v2/service/s3vectors v1.18.3
	github.com/aws/aws-sdk-go-v2/service/sagemaker v1.294.1
	github.com/aws/aws-sdk-go-v2/service/savingsplans v1.41.8
	github.com/aws/aws-sdk-go-v2/service/scheduler v1.27.3
	github.com/aws/aws-sdk-go-v2/service/schemas v1.43.15
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.51.3
	github.com/aws/aws-sdk-go-v2/service/securityhub v1.88.3
	github.com/aws/aws-sdk-go-v2/service/securityir v1.20.8
	github.com/aws/aws-sdk-go-v2/service/securitylake v1.34.15
	github.com/aws/aws-sdk-go-v2/service/serverlessapplicationrepository v1.39.15
	github.com/aws/aws-sdk-go-v2/service/servicecatalog v1.50.3
	github.com/aws/aws-sdk-go-v2/service/servicecatalogappregistry v1.44.15
	github.com/aws/aws-sdk-go-v2/service/servicediscovery v1.50.3
	github.com/aws/aws-sdk-go-v2/service/servicequotas v1.43.15
	github.com/aws/aws-sdk-go-v2/service/ses v1.43.3
	github.com/aws/aws-sdk-go-v2/service/sesv2 v1.80.3
	github.com/aws/aws-sdk-go-v2/service/sfn v1.53.3
	github.com/aws/aws-sdk-go-v2/service/shield v1.44.3
	github.com/aws/aws-sdk-go-v2/service/signer v1.41.15
	github.com/aws/aws-sdk-go-v2/service/sns v1.48.3
	github.com/aws/aws-sdk-go-v2/service/sqs v1.53.3
	github.com/aws/aws-sdk-go-v2/service/ssm v1.84.3
	github.com/aws/aws-sdk-go-v2/service/ssmcontacts v1.41.9
	github.com/aws/aws-sdk-go-v2/service/ssmincidents v1.48.8
	github.com/aws/aws-sdk-go-v2/service/ssmquicksetup v1.17.15
	github.com/aws/aws-sdk-go-v2/service/ssmsap v1.35.15
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.8
	github.com/aws/aws-sdk-go-v2/service/ssoadmin v1.53.3
	github.com/aws/aws-sdk-go-v2/service/storagegateway v1.52.15
	github.com/aws/aws-sdk-go-v2/service/sts v1.54.0
	github.com/aws/aws-sdk-go-v2/service/swf v1.44.3
	github.com/aws/aws-sdk-go-v2/service/synthetics v1.53.8
	github.com/aws/aws-sdk-go-v2/service/taxsettings v1.30.3
	github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb v1.33.7
	github.com/aws/aws-sdk-go-v2/service/timestreamquery v1.46.9
	github.com/aws/aws-sdk-go-v2/service/timestreamwrite v1.45.9
	github.com/aws/aws-sdk-go-v2/service/transcribe v1.68.3
	github.com/aws/aws-sdk-go-v2/service/transfer v1.86.11
	github.com/aws/aws-sdk-go-v2/service/uxc v1.9.8
	github.com/aws/aws-sdk-go-v2/service/verifiedpermissions v1.44.4
	github.com/aws/aws-sdk-go-v2/service/vpclattice v1.34.3
	github.com/aws/aws-sdk-go-v2/service/waf v1.40.9
	github.com/aws/aws-sdk-go-v2/service/wafregional v1.40.9
	github.com/aws/aws-sdk-go-v2/service/wafv2 v1.89.0
	github.com/aws/aws-sdk-go-v2/service/wellarchitected v1.51.3
	github.com/aws/aws-sdk-go-v2/service/workmail v1.45.15
	github.com/aws/aws-sdk-go-v2/service/workspaces v1.87.1
	github.com/aws/aws-sdk-go-v2/service/workspacesweb v1.48.8
	github.com/aws/aws-sdk-go-v2/service/xray v1.46.10
	github.com/aws/smithy-go v1.28.11
	github.com/beevik/etree v1.8.1
	github.com/cedar-policy/cedar-go v1.9.4
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc
	github.com/dlclark/regexp2 v1.12.0
	github.com/gertd/go-pluralize v0.2.1
	github.com/goccy/go-yaml v1.19.2
	github.com/google/go-cmp v0.7.0
	github.com/google/uuid v1.6.0
	github.com/hashicorp/aws-cloudformation-resource-schema-sdk-go v0.24.0
	github.com/hashicorp/aws-sdk-go-base/v2 v2.0.0-beta.76
	github.com/hashicorp/awspolicyequivalence v1.8.0
	github.com/hashicorp/cli v1.1.7
	github.com/hashicorp/go-cleanhttp v0.5.2
	github.com/hashicorp/go-cty v1.5.0
	github.com/hashicorp/go-hclog v1.6.3
	github.com/hashicorp/go-multierror v1.1.1
	github.com/hashicorp/go-set/v3 v3.0.1
	github.com/hashicorp/go-uuid v1.0.4
	github.com/hashicorp/go-version v1.9.0
	github.com/hashicorp/hcl/v2 v2.25.0
	github.com/hashicorp/terraform-json v0.29.0
	github.com/hashicorp/terraform-plugin-framework v1.19.0
	github.com/hashicorp/terraform-plugin-framework-jsontypes v0.2.0
	github.com/hashicorp/terraform-plugin-framework-timeouts v0.7.0
	github.com/hashicorp/terraform-plugin-framework-timetypes v0.5.0
	github.com/hashicorp/terraform-plugin-framework-validators v0.19.0
	github.com/hashicorp/terraform-plugin-go v0.31.0
	github.com/hashicorp/terraform-plugin-log v0.11.0
	github.com/hashicorp/terraform-plugin-mux v0.23.1
	github.com/hashicorp/terraform-plugin-sdk/v2 v2.41.1
	github.com/hashicorp/terraform-plugin-testing v1.16.0
	github.com/jaswdr/faker/v2 v2.10.0
	github.com/jmespath/go-jmespath v0.4.0
	github.com/mattbaird/jsonpatch v0.0.0-20240118010651-0ba75a80ca38
	github.com/mitchellh/copystructure v1.2.0
	github.com/mitchellh/go-homedir v1.1.0
	github.com/mitchellh/go-testing-interface v1.14.1
	github.com/mitchellh/mapstructure v1.5.0
	github.com/pquerna/otp v1.5.0
	github.com/shopspring/decimal v1.6.0
	go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws v0.71.0
	go.opentelemetry.io/otel v1.47.0
	golang.org/x/crypto v0.59.0
	golang.org/x/text v0.44.0
	golang.org/x/tools v0.53.0
	gopkg.in/dnaeon/go-vcr.v4 v4.0.8
)

require (
	dario.cat/mergo v1.0.2 // indirect
	github.com/Masterminds/goutils v1.1.1 // indirect
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/Masterminds/sprig/v3 v3.3.0 // indirect
	github.com/agext/levenshtein v1.2.3 // indirect
	github.com/apparentlymart/go-textseg/v15 v15.0.0 // indirect
	github.com/apparentlymart/go-textseg/v17 v17.0.1 // indirect
	github.com/armon/go-radix v1.0.0 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.29 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.15 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.15 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.27 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.15 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.8 // indirect
	github.com/bgentry/speakeasy v0.2.0 // indirect
	github.com/boombuler/barcode v1.0.1-0.20190219062509-6c824513bacc // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cloudflare/circl v1.6.5 // indirect
	github.com/evanphx/json-patch v0.5.2 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/go-json-experiment/json v1.27.2 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-checkpoint v0.5.0 // indirect
	github.com/hashicorp/go-plugin v1.8.0 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.8 // indirect
	github.com/hashicorp/hc-install v0.10.0 // indirect
	github.com/hashicorp/logutils v1.0.0 // indirect
	github.com/hashicorp/terraform-exec v0.25.3 // indirect
	github.com/hashicorp/terraform-registry-address v0.5.0 // indirect
	github.com/hashicorp/terraform-svchost v0.2.1 // indirect
	github.com/hashicorp/yamux v0.1.2 // indirect
	github.com/huandu/xstrings v1.6.1 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/oklog/run v1.2.0 // indirect
	github.com/posener/complete v1.2.3 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/vmihailenco/msgpack v4.0.4+incompatible // indirect
	github.com/vmihailenco/msgpack/v5 v5.4.1 // indirect
	github.com/vmihailenco/tagparser/v2 v2.0.0 // indirect
	github.com/xeipuuv/gojsonpointer v0.0.0-20190905194746-02993c407bfb // indirect
	github.com/xeipuuv/gojsonreference v0.0.0-20180127040603-bd5ef7bd5415 // indirect
	github.com/xeipuuv/gojsonschema v1.2.0 // indirect
	github.com/zclconf/go-cty v1.19.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	google.golang.org/appengine v1.6.8 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
	google.golang.org/grpc v1.85.0-dev.0.20260825072537-93e31b48545e // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

// Addresses https://github.com/hashicorp/terraform-provider-aws/issues/50292
// https://github.com/goccy/go-yaml/pull/949
replace github.com/goccy/go-yaml => github.com/gdavison/go-yaml v0.0.0-20261007181749-9c42d2998a88
