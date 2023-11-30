Feature: Handle Enat Bank Callbacks
  As a  User
  I want to be able to handle enat bank callbacks
  So that I can process payment

  Background:
    Given A merchant is registered in the system
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

  @Passed
  Scenario: Callback should successfull
    Given there is a processing payment:
      | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                | status_code | split_bill | description         | full_name    | phone_number | email           |
      | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PROCESSING  | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
    And the callback confirmation data:
      | error_code | conversation_id                      | mobile_number | trans_date_time     |
      | 0          | eaa280c5-5b26-4943-930c-bf7cbcb10002 | 251951109000  | 2024-01-01T12:00:00 |
    When the banks send Callback for processing payment
    Then the callback should successful
    And the payment should be "WEBHOOK_PENDING"

  @Failed
  Scenario: Callback should fail
    Given there is a processing payment:
      | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                | status_code | split_bill | description         | full_name    | phone_number | email           |
      | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PROCESSING  | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |

    And the callback confirmation data:
      | error_code | conversation_id                      | mobile_number | trans_date_time     |
      | 2          | eaa280c5-5b26-4943-930c-bf7cbcb10002 | 251951109000  | 2024-01-01T12:00:00 |
    When the banks send Callback for processing payment
    Then the callback should successful
    And the payment should be "FAILED"

