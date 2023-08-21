Feature: Get User Subscription by ID
  As a user
  I want to retrieve my subscription details by providing its ID
  So that I can manage my subscription effectively

  Background:
    Given the user has a valid subscription ID

  Scenario: User successfully gets their subscription by ID
    When the user requests their subscription with the valid ID
    Then the system should return the subscription details
    And the response status code should be 200

  Scenario: User provides an invalid ID
    When the user requests their subscription with an invalid ID
    Then the system should return an error message
    And the response status code should be 404
