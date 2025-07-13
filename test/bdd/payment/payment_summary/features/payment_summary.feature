Feature: Payment Type Summary
  As a merchant
  I want to get a summary of payment types and methods
  So that I can understand my payment distribution

  Background:
    Given A merchant is registered in the system
      | name                | status | merchant_name | email             | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
      | Sewasew Multi Media | ACTIVE | Abebe         | abebe@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456780 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "view-payment-type-summary" permission

  @Successful
  Scenario: Successful summary with multiple payment types
    Given I have the following successful payments in the current window:
      | payment_type | payment_method | amount |
      | RECURRING    | TELEBIRR       | 100.00 |
      | RECURRING    | TELEBIRR       | 200.00 |
      | ONETIME      | ENAT_BANK      | 150.00 |
      | BILLER       | ZEMEN          | 50.00  |
    When I request payment type summary for merchant "merchant_id"
    Then the response should contain:
      | subscription_total | onetime_total | biller_total | subscription_pct | onetime_pct | biller_pct |
      | 300.00             | 150.00        | 50.00        | 60.00            | 30.00       | 10.00      |
    And the payment methods breakdown should be:
      | name      | count | pct   |
      | TELEBIRR  | 2     | 50.00 |
      | ENAT_BANK | 1     | 25.00 |
      | ZEMEN     | 1     | 25.00 |

  @Successful
  Scenario: Only recurring payments
    Given I have the following successful payments in the current window:
      | payment_type | payment_method | amount |
      | RECURRING    | MPESA          | 100.00 |
      | RECURRING    | MPESA          | 200.00 |
    When I request payment type summary for merchant "merchant_id"
    Then the response should contain:
      | subscription_total | onetime_total | biller_total | subscription_pct | onetime_pct | biller_pct |
      | 300.00             | 0.00          | 0.00         | 100.00           | 0.00        | 0.00       |
    And the payment methods breakdown should be:
      | name  | count | pct    |
      | MPESA | 2     | 100.00 |

  @Successful
  Scenario: No payments in window
    Given I have no payments in the current window
    When I request payment type summary for merchant "merchant_id" with arbitrary parameters:
      | parameter  | value                |
      | start_date | 2023-01-01T00:00:00Z |
      | end_date   | 2023-01-02T00:00:00Z |
    Then the response should contain:
      | subscription_total | onetime_total | biller_total | subscription_pct | onetime_pct | biller_pct |
      | 0.00               | 0.00          | 0.00         | 0.00             | 0.00        | 0.00       |
    And the payment methods breakdown should be empty

  @Failed
  Scenario: Missing current window start
    Given I have payments in the system
    When I request payment type summary for merchant "merchant_id" without the "start_date" parameter
    Then the system should display error "start date is required"

  @Failed
  Scenario: Missing current window end
    Given I have payments in the system
    When I request payment type summary for merchant "merchant_id" without the "end_date" parameter
    Then the system should display error "end date is required"

  @Failed
  Scenario: Current window start not before end
    Given I have payments in the system
    When I request payment type summary for merchant "merchant_id" with arbitrary parameters:
      | parameter  | value                |
      | start_date | 2023-02-01T00:00:00Z |
      | end_date   | 2023-01-01T00:00:00Z |
    Then the system should display error "end date must be after start date"
