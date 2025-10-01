Feature: List Subscription Plans
  As a user
  I want to list available subscription plans
  So that I can choose a product to subscribe to

  Background:
    Given I have a valid user account
    And I have a valid device fingerprint "test-device-12345"
    And I am authenticated with a valid JWT token

  Scenario: User lists subscription plans successfully
    Given there are a list of subscription products:
      | name                 | description            | status |
      | Sewasew Music Stream | music streaming app    | ACTIVE |
      | Ride Plus            | ride hailing service   | ACTIVE |
    When the user sends list subscription plans request
    Then the user should get the list of subscription products