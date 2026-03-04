package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/rds"
)

var (
	rdsClient       *rds.Client
	targetInstances []string
)

func init() {
	targetInstances = getTargetInstances()

	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("AWS設定の読み込みに失敗しました: %v", err)
	}
	rdsClient = rds.NewFromConfig(cfg)
}

func getTargetInstances() []string {
	if envVal := os.Getenv("TARGET_INSTANCES"); envVal != "" {
		instances := strings.Split(envVal, ",")
		for i := range instances {
			instances[i] = strings.TrimSpace(instances[i])
		}
		return instances
	}
	return []string{"tobu-dev-rdspostgres"}
}

func processInstance(ctx context.Context, instanceID string) error {
	describeOutput, err := rdsClient.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
		DBInstanceIdentifier: aws.String(instanceID),
	})
	if err != nil {
		return fmt.Errorf("describe_db_instances失敗 (%s): %w", instanceID, err)
	}

	if len(describeOutput.DBInstances) == 0 {
		return fmt.Errorf("インスタンスが見つかりません: %s", instanceID)
	}

	dbStatus := aws.ToString(describeOutput.DBInstances[0].DBInstanceStatus)
	log.Printf("Target: %s, Status: %s", instanceID, dbStatus)

	switch dbStatus {
	case "available":
		_, err := rdsClient.StopDBInstance(ctx, &rds.StopDBInstanceInput{
			DBInstanceIdentifier: aws.String(instanceID),
		})
		if err != nil {
			return fmt.Errorf("停止コマンド送信失敗 (%s): %w", instanceID, err)
		}
		log.Printf("停止コマンドを送信しました: %s", instanceID)
	case "stopped":
		log.Printf("既に停止しています: %s", instanceID)
	case "stopping":
		log.Printf("現在停止処理中です: %s", instanceID)
	default:
		log.Printf("停止できないステータスです (%s): %s", dbStatus, instanceID)
	}

	return nil
}

func handleRequest(ctx context.Context, event json.RawMessage) (map[string]string, error) {
	for _, instanceID := range targetInstances {
		if err := processInstance(ctx, instanceID); err != nil {
			log.Printf("エラーが発生しました: %v", err)
		}
	}
	return map[string]string{"status": "Check Complete"}, nil
}

func main() {
	lambda.Start(handleRequest)
}
