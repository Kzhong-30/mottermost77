# Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
# See LICENSE.txt for license information.

variable "REGISTRY" {
  default = "docker.io"
}

variable "IMAGE_NAME" {
  default = "mattermost/mattermost-team-edition"
}

variable "TAG" {
  default = "dev"
}

variable "BUILD_NUMBER" {
  default = "dev"
}

variable "BUILD_HASH" {
  default = "none"
}

variable "BUILD_ENTERPRISE_READY" {
  default = "false"
}

group "default" {
  targets = ["mattermost"]
}

target "mattermost" {
  dockerfile = "Dockerfile.multiarch"
  context = "../.."
  platforms = ["linux/amd64", "linux/arm64"]
  tags = [
    "${REGISTRY}/${IMAGE_NAME}:${TAG}",
    "${REGISTRY}/${IMAGE_NAME}:${TAG}-${BUILD_HASH}"
  ]
  args = {
    BUILD_NUMBER = BUILD_NUMBER
    BUILD_HASH = BUILD_HASH
    BUILD_ENTERPRISE_READY = BUILD_ENTERPRISE_READY
  }
  output = ["type=registry"]
}

target "mattermost-local" {
  inherits = ["mattermost"]
  platforms = ["linux/amd64"]
  output = ["type=docker"]
}

target "mattermost-enterprise" {
  inherits = ["mattermost"]
  args = {
    BUILD_ENTERPRISE_READY = "true"
  }
  tags = [
    "${REGISTRY}/mattermost/mattermost-enterprise-edition:${TAG}",
    "${REGISTRY}/mattermost/mattermost-enterprise-edition:${TAG}-${BUILD_HASH}"
  ]
}
