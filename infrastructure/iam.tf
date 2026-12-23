resource "aws_iam_policy" "lab" {
  name        = "DevSecOpsLab10Policy"
  description = "Read-only access to application storage"

  policy = jsonencode({
    Version = "2012-10-17"

    Statement = [
      {
        Sid      = "ReadApplicationObjects"
        Effect   = "Allow"
        Action   = "s3:GetObject"
        Resource = "${aws_s3_bucket.lab.arn}/*"
      },
      {
        Sid      = "DecryptApplicationObjects"
        Effect   = "Allow"
        Action   = "kms:Decrypt"
        Resource = aws_kms_key.storage.arn

        Condition = {
          StringEquals = {
            "kms:ViaService" = "s3.eu-north-1.amazonaws.com"
          }
        }
      }
    ]
  })
}
