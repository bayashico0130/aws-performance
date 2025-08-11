import boto3

def describe_security_groups():
    ec2 = boto3.client("ec2")

    try:
        response = ec2.describe_security_groups()

        for group in response["SecurityGroups"]:
            print(
                f"Found Security Group {group['GroupName']}, "
                f"vpc id {group.get('VpcId', 'unknown')} "
                f"and description {group.get('Description', 'none')}"
            )

    except Exception as e:
        print(f"Error: {e}")


if __name__ == "__main__":
    describe_security_groups()
