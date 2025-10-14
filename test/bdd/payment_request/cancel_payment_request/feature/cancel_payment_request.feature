Feature: Cancel Payment Request
  As a requester of a payment request
  I want to cancel payment requests I have sent
  So that I can withdraw requests I no longer need

  Background:
    Given I am registered on the system:
      | user_id   | first_name | middle_name | last_name | email                 | phone_number | wallet_id                                 |
      | requester | John       | M           | Doe       | john2.doe@test.com    | 1234567899   | 1000-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | payer     | Jane       | S           | Smith     | jane2.smith@test.com  | 4234567894   | 1001-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | other     | Bob        | T           | Johnson   | bob2.johnson@test.com | 7234567893   | 1002-3e8395e8-c554-45b2-b87c-0751507cd55b |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

  @happy @cancel-payment-request
  Scenario: Successfully cancel a payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    When I cancel the payment request with:
      | reason             |
      | No longer needed   |
    Then the request should succeed with status code 200
    And the payment request should have status "CANCELED"
    And the payment request should have cancel reason "No longer needed"

  @happy @cancel-payment-request-default-reason
  Scenario: Successfully cancel payment request with default reason
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "50.00" with note "Coffee money"
    When I cancel the payment request with empty reason
    Then the request should succeed with status code 200
    And the payment request should have status "CANCELED"
    And the payment request should have cancel reason "Canceled by requester"

  @error @cancel-non-existent-request
  Scenario: Fail to cancel non-existent payment request
    Given I am authenticated as user "requester"
    When I cancel a payment request with id "550e8400-e29b-41d4-a716-446655440000" with:
      | reason             |
      | No longer needed   |
    Then the request should fail with status code 404
    And I should get error message "payment request not found"

  @error @cancel-request-as-non-requester
  Scenario: Fail to cancel payment request as non-requester
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    When I am authenticated as user "payer"
    And I cancel the payment request with:
      | reason             |
      | No longer needed   |
    Then the request should fail with status code 404
    And I should get error message "payment request not found or access denied"

  @error @cancel-accepted-request
  Scenario: Fail to cancel an already accepted payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    And I am authenticated as user "payer"
    And I have already accepted the payment request
    When I am authenticated as user "requester"
    And I cancel the payment request with:
      | reason                |
      | Changed my mind       |
    Then the request should fail with status code 400
    And I should get error message "payment request cannot be canceled"

  @error @cancel-declined-request
  Scenario: Fail to cancel an already declined payment request
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    And I am authenticated as user "payer"
    And I have declined the payment request with reason "Cannot pay now"
    When I am authenticated as user "requester"
    And I cancel the payment request with:
      | reason             |
      | No longer needed   |
    Then the request should fail with status code 400
    And I should get error message "payment request cannot be canceled"