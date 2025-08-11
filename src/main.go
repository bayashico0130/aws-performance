package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func main() {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Fatalf("unable to load SDK config: %v", err)
	}

	client := ec2.NewFromConfig(cfg)
	var wg sync.WaitGroup

	wg.Add(1)

	go func() error {
		defer wg.Done()
		if err := describeSecurityGroups(client); err != nil {
			log.Fatalf("failed to describe security groups: %v", err)
			return err
		}
		return nil
	}()
	wg.Wait()

	// if err := describeSecurityGroups(client); err != nil {
	// 	log.Fatalf("failed to describe security groups: %v", err)
	// }
}

func describeSecurityGroups(client *ec2.Client) error {
	output, err := client.DescribeSecurityGroups(context.TODO(), &ec2.DescribeSecurityGroupsInput{})
	if err != nil {
		return fmt.Errorf("API call failed: %w", err)
	}

	for _, group := range output.SecurityGroups {
		printSecurityGroup(group)
	}
	return nil
}

func printSecurityGroup(group types.SecurityGroup) {
	groupName := getStringValue(group.GroupName)
	groupID := getStringValue(group.GroupId)
	vpcID := getStringValue(group.VpcId)
	description := getStringValue(group.Description)

	fmt.Printf("Found Security Groups %s (%s), vpc id %s and description %s\n",
		groupName, groupID, vpcID, description)
}

func getStringValue(s *string) string {
	if s == nil {
		return "unknown"
	}
	return *s
}
