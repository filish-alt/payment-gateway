Feature: Accept Payment Request
  As a payer of a payment request
  I want to accept payment requests sent to me
  So that I can proceed to make the requested payment

  Background:
    Given I am registered on the system:
      | user_id   | first_name | middle_name | last_name | email                 | phone_number | wallet_id                                 |
      | requester | John       | M           | Doe       | john2.doe@test.com    | 1234567899   | 1000-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | payer     | Jane       | S           | Smith     | jane2.smith@test.com  | 4234567894   | 1001-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | other     | Bob        | T           | Johnson   | bob2.johnson@test.com | 7234567893   | 1002-3e8395e8-c554-45b2-b87c-0751507cd55b |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

  @happy @accept-payment-request
  Scenario: Successfully accept a payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    When I am authenticated as user "payer"
    And I accept the payment request with:
      | return_url                    |
      | https://example.com/success   |
    Then the request should succeed with status code 200
    And I should get a payment intent
    And the payment intent amount should be "100.00"
    And the payment intent payer should be "payer"
    And the payment intent participant should be "requester"
    And the original payment request status should be "ACCEPTED"

  @happy @accept-payment-request-default-return-url
  Scenario: Successfully accept payment request with default return URL
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "50.00" with note "Coffee money"
    When I am authenticated as user "payer"
    And I accept the payment request with:
      | return_url                    |
      | https://example.com/payment   |
    Then the request should succeed with status code 200
    And I should get a payment intent

  @error @accept-non-existent-request
  Scenario: Fail to accept non-existent payment request
    Given I am authenticated as user "payer"
    When I accept a payment request with id "550e8400-e29b-41d4-a716-446655440000" with:
      | return_url                    |
      | https://example.com/success   |
    Then the request should fail with status code 404
    And I should get error message "payment request not found"

  @error @accept-request-as-non-payer
  Scenario: Fail to accept payment request as non-payer
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    When I am authenticated as user "other"
    And I accept the payment request with:
      | return_url                    |
      | https://example.com/success   |
    Then the request should fail with status code 404
    And I should get error message "payment request not found or access denied"

  @error @accept-declined-request
  Scenario: Fail to accept an already declined payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    And I am authenticated as user "payer"
    And I have declined the payment request with reason "Cannot pay now"
    When I accept the payment request with:
      | return_url                    |
      | https://example.com/success   |
    Then the request should fail with status code 400
    And I should get error message "payment request cannot be accepted"

  @error @accept-expired-request
  Scenario: Fail to accept an expired payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money" that expires in the past
    When I am authenticated as user "payer"
    And I accept the payment request with:
      | return_url                    |
      | https://example.com/success   |
    Then the request should fail with status code 400
    And I should get error message "payment request cannot be accepted"

  @error @accept-cancelled-request
  Scenario: Fail to accept a cancelled payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    And I have cancelled the payment request with reason "No longer needed"
    When I am authenticated as user "payer"
    And I accept the payment request with:
      | return_url                    |
      | https://example.com/success   |
    Then the request should fail with status code 400
    And I should get error message "payment request cannot be accepted"

  @error @accept-already-accepted-request
  Scenario: Fail to accept an already accepted payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    And I am authenticated as user "payer"
    And I have already accepted the payment request
    When I accept the payment request with:
      | return_url                    |
      | https://example.com/success   |
    Then the request should fail with status code 400
    And I should get error message "payment request cannot be accepted"

  @error @invalid-return-url
  Scenario: Fail to accept payment request with invalid return URL
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    When I am authenticated as user "payer"
    And I accept the payment request with:
      | return_url     |
      | invalid-url    |
    Then the request should fail with status code 400
    And I should get field error message "return URL must be a valid URL"

  @error @missing-return-url
  Scenario: Fail to accept payment request without return URL
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    When I am authenticated as user "payer"
    And I accept the payment request with empty data
    Then the request should fail with status code 400
    And I should get field error message "return URL is required"