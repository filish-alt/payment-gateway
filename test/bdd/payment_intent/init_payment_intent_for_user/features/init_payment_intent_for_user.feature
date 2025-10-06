Feature: Initialize Payment Intent For User
  As a registered user
  I want to create a payment intent for a merchant
  So that I can make payments without providing customer details

  Background:
    Given A merchant is registered in the system
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | Test Merchant | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a user

  Scenario: Successfully create payment intent for authenticated user
    Given I fill out the user payment intent details
      | amount | description     | return_url                 |
      | 100.50 | Online purchase | https://example.com/return |
    And I send request to initialize payment intent for user
    Then Payment intent should be created successfully
    And The response should contain payment intent details

  Scenario: Successfully create payment intent with optional fields
    Given I fill out the user payment intent details
      | amount | description     | return_url                   |
      | 250.75 | Premium service | https://merchant.com/success |
    And I send request to initialize payment intent for user
    Then Payment intent should be created successfully
    And The response should contain payment intent details

  Scenario: Fail to create payment intent with invalid amount
    Given I fill out the user payment intent details
      | amount | description    | return_url                 |
      | 0      | Invalid amount | https://example.com/return |
    And I send request to initialize payment intent for user
    Then Payment intent should fail to create
    And The error message should be "value must be greater than or equal to 1"
