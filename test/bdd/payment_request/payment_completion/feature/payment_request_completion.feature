Feature: Payment Request Completion
  As a payment system
  I want to mark payment requests as PAID when the associated payment is completed
  So that the payment request status reflects the actual payment state

  Background:
    Given I am registered on the system:
      | user_id   | first_name | middle_name | last_name | email                 | phone_number |
      | requester | John       | M           | Doe       | john.doe@test.com     | 1234567899   |
      | payer     | Jane       | S           | Smith     | jane.smith@test.com   | 4234567894   |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

  @happy @payment-completion
  Scenario: Payment request is marked as PAID when payment succeeds
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    And I am authenticated as user "payer"
    And I have accepted the payment request creating a payment intent
    When the payment provider sends successful callback for the payment intent
    Then the payment request status should be "PAID"
    And the payment intent status should be "SUCCEEDED"

  @edge-case @payment-completion-failure
  Scenario: Payment request status revert to PENDING when payment fails
    Given I am authenticated as user "requester"
    And I have created a payment request to "payer" for amount "100.00" with note "Lunch money"
    And I am authenticated as user "payer"
    And I have accepted the payment request creating a payment intent
    When the payment provider sends failed callback for the payment intent
    Then the payment request status should be "PENDING"
    And the payment intent status should be "FAILED"