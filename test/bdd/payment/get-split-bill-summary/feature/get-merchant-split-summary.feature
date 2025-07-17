Feature: Get Merchant Split summary
  As a merchant
  I want to see my split payment earnings summary
  So that I can track my main earnings and partner merchant performance

  Background:
    Given a merchant has been registered in the system:
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    And the merchant has payment with the following details:
      | amount | currency     | status    | payment_type        | created_at            | callback_url                  | return_url                 | full_name     | phone_number | email            | tin_number    |
      | 100    | ETB          | SUCCEEDED | ONETIME             | 2025-06-01T10:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109000 | 1abebe@gmail.com | 0987654321    |
      | 100    | ETB          | SUCCEEDED | ONETIME             | 2025-06-02T12:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109001 | 2abebe@gmail.com | 0987654322    |
      | 300    | ETB          | SUCCEEDED | ONETIME             | 2025-06-03T09:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109002 | 3abebe@gmail.com | 0987654323    |
      | 300    | ETB          | SUCCEEDED | ONETIME             | 2025-05-01T14:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109003 | 4abebe@gmail.com | 0987654324    |
      | 400    | ETB          | SUCCEEDED | ONETIME             | 2025-05-23T16:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109004 | 5abebe@gmail.com | 0987654325    |
      | 300    | ETB          | SUCCEEDED | ONETIME             | 2025-05-31T11:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109005 | 6abebe@gmail.com | 0987654326    |
      | 400    | ETB          | SUCCEEDED | ONETIME             | 2025-06-30T16:00:00Z  | https://example.com/callback  | https://example.com/return | abebe kebede  | 251951109006 | 7abebe@gmail.com | 0987654327    |
    And I am logged in as a merchant user
    And I have the "get-split-summary" permission

 @Passed 
 Scenario: Successfully fetch split dashboard with monthly period
  When the merchant sends GET the split dashboard summary request with:
    | period_type        | current_start_date    | current_end_date      | previous_start_date   | previous_end_date     |
    | MONTH              | 2025-06-01T00:00:00Z  | 2025-06-30T23:59:59Z  | 2025-05-01T00:00:00Z  | 2025-05-31T23:59:59Z  |
  Then the response status should be 200

@Failed
 Scenario: Failed fetch split dashboard invalid start date and end date
  When the merchant sends GET the split dashboard summary request with:
    | period_type        | current_start_date    | current_end_date      | previous_start_date   | previous_end_date     |
    | WEEK               | 2025-06-30T00:00:00Z  | 2025-06-01T23:59:59Z  | 2025-05-01T00:00:00Z  | 2025-05-31T23:59:59Z  |
  Then the response status should be 400

