Feature: Generate Login Challenge
  As a user
  I want to generate a login challenge
  So that I can login with biometric

  Background:
    Given I have a valid user account
    And I am authenticated with a valid JWT token

  Scenario: Successfully generate login challenge
    Given I set a device ID "6f1d2c3a4b5e7f89" in the request header
    When I send a login challenge request
    Then the login challenge should be generated successfully
    And I should receive a success response with challenge data

  Scenario: Fail to generate login challenge without authentication
    Given I do not have a valid JWT token
    And I set a device ID "6f1d2c3a4b5e7f89" in the request header
    When I send a login challenge request
    Then I should receive an unauthorized error

  Scenario: Fail to generate login challenge when device ID is missing in the header
    Given I set a device ID "" in the request header
    When I send a login challenge request
    Then I should receive a bad request error with message "device id is required"