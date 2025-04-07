Feature: Payout Functionality

    As a system administrator
    I want to initiate payouts to registered merchants automatically via a cron job
    So that the system can disburse funds to active merchants with a positive account balance

    Background:
        Given the following registered merchants:
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    Scenario: Successful Payout to Enat bank account
        Given the merchant has an active Account and a balance
            | account   | account_number    | status | balance |
            | ENAT_BANK | 02786863487786312 | ACTIVE | 900     |
        When the payout is initiated by a cron job
        Then the payout is successful

    Scenario: Successful Payout to telebirr account
        Given the merchant has an active Account and a balance
            | account   | account_number    | status | balance |
            | TELEBIRR  | +251953136922     | ACTIVE | 900     |
        When the payout is initiated by a cron job
        And the payout is successfully processed by the payment provider
        Then the payout is successful

    Scenario: Failed to Payout to telebirr account
        Given the merchant has an active Account and a balance
            | account   | account_number    | status | balance |
            | TELEBIRR  | +251953136922     | ACTIVE | 900     |
        When the payout is initiated by a cron job
        And the payout is failed to be processed by the payment provider
        Then the payout is failed

