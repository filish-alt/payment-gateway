Feature: Handle TopUp Payment Callbacks
  As a System
  I want to handle topup payment callbacks
  So that wallet top-ups are processed correctly

  Background:
    Given a user has been registered in the system:
      | first_name | last_name | phone        | email             | status |
      | John       | Doe       | 251900123456 | john.doe@test.com | ACTIVE |

  @happy
  Scenario: Successfully process topup callback
    Given there is a topup payment intent:
      | amount | currency | payment_type | status     | payment_method |
      | 100    | ETB      | TOPUP        | PROCESSING | TELEBIRR       |
    When the payment provider sends successful topup callback
    Then the topup callback should be processed successfully
    And the payment intent status should be "SUCCEEDED"
    And the user wallet should be credited with the topup amount

  @failed
  Scenario: Process failed topup callback
    Given there is a topup payment intent:
      | amount | currency | payment_type | status     | payment_method |
      | 100    | ETB      | TOPUP        | PROCESSING | TELEBIRR       |
    When the payment provider sends failed topup callback
    Then the topup callback should be processed for failure
    And the payment intent status should be "FAILED"
    And the user wallet should not be credited

