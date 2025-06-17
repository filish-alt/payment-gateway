Feature: Transfer Balance Between Merchant Wallets
    As a merchant user
    I want to transfer balance from my wallet to another merchant's wallet
    So that I can share revenue or fulfill partnership agreements

    Background:
        Given A merchant is registered in the system
            | name            | status | merchant_name | email              | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail          | return_url                 | callback_url                 |
            | source merchant | ACTIVE | source        | source@example.com | 0955555551   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Source merchant | https://example.com/return | https://example.com/callback |
        And A partner merchant is registered in the system
            | name             | status | merchant_name | email               | phone_number | address          | license_document | license_number | tin_number | secret         | logo      | recurring | detail           | return_url                 | callback_url                 |
            | partner merchant | ACTIVE | partner       | partner@example.com | 0955555552   | 456 Oak St, City | license2.pdf     | LIC54321       | 0987654321 | partner_secret | logo2.png | yes       | Partner merchant | https://partner.com/return | https://partner.com/callback |
        And an approved partnership exists between the merchants
            | amount | amount_type | is_approved | third_party_id             |
            | 10.0   | PERCENT     | YES         | 11234567889099867564323456 |
        And a payment intent is completed for the source merchant
            | amount | status    | payment_type |
            | 1000.0 | SUCCEEDED | ONETIME      |
        And I am logged in as the source merchant with "wallet-to-wallet-transfer" permissions

    Scenario: Successfully transfer flat amount between merchant wallets
        Given I want to transfer balance to the partner merchant
        When I provide the transfer details for flat amount
            | amount | amount_type | reference            | reference_key |
            | 100.0  | FLAT        | Payment for services | reference_key |
        And I submit the balance transfer request
        Then the transfer should be created successfully
        And the response should contain transfer details
            | field                  | expected_value |
            | status                 | COMPLETED      |
            | actual_transfer_amount | 100.0          |
            | amount_type            | FLAT           |

    Scenario: Successfully transfer percentage amount based on payment intent
        Given I want to transfer balance to the partner merchant
        When I provide the transfer details for percentage amount
            | amount | amount_type | reference          | reference_key |
            | 15.0   | FLAT        | Commission payment | reference_key |
        And I submit the balance transfer request
        Then the transfer should be created successfully
        And the response should contain transfer details
            | field                  | expected_value |
            | status                 | COMPLETED      |
            | actual_transfer_amount | 15.0           |
            | amount_type            | FLAT           |

    Scenario: Transfer using partnership default configuration
        Given I want to transfer balance to the partner merchant
        When I provide minimal transfer details using partnership defaults
            | reference       | reference_key |
            | Auto commission | reference_key |
        And I submit the balance transfer request
        Then the transfer should be created successfully
        And the partnership defaults should be applied
        And the response should contain transfer details
            | field                  | expected_value |
            | status                 | COMPLETED      |
            | actual_transfer_amount | 100.0          |
            | amount_type            | PERCENT        |

    Scenario: Transfer fails with insufficient balance
        Given the source merchant has insufficient balance
            | balance |
            | 50.0    |
        When I provide the transfer details for flat amount
            | amount | amount_type | reference            | reference_key |
            | 100.0  | FLAT        | Payment for services | reference_key |
        And I submit the balance transfer request
        Then the request should fail with "insufficient balance" error

    Scenario: Transfer fails when trying to transfer to same merchant
        When I provide the transfer details to same merchant
            | amount | amount_type | reference        | reference_key |
            | 10.0   | FLAT        | Invalid transfer | reference_key |
        And I submit the balance transfer request
        Then the request should fail with "cannot transfer to the same merchant" error

    Scenario: Transfer fails with unapproved partnership
        Given the partnership is not approved
        When I provide the transfer details for flat amount
            | amount | amount_type | reference            | reference_key |
            | 10.0   | FLAT        | Payment for services | reference_key |
        And I submit the balance transfer request
        Then the request should fail with "partnership is not approved" error

    Scenario: Transfer fails with incomplete payment intent
        Given a payment intent exists but is not completed
            | amount | status  | payment_type |
            | 10.0   | PENDING | ONETIME      |
        When I provide the transfer details for percentage amount
            | amount | amount_type | reference          | reference_key |
            | 15.0   | PERCENT     | Commission payment | reference_key |
        And I submit the balance transfer request
        Then the request should fail with "payment is not completed" error

    Scenario: Transfer fails with invalid percentage amount
        When I provide the transfer details with invalid percentage
            | amount | amount_type | reference          | reference_key |
            | 1000.0 | PERCENT     | Invalid percentage | reference_key |
        And I submit the balance transfer request
        Then the request should fail with field "percentage amount cannot exceed 100" error

    Scenario Outline: Transfer validation scenarios
        When I provide invalid transfer details
            | amount   | amount_type   | reference   | reference_key   | error_message   |
            | <amount> | <amount_type> | <reference> | <reference_key> | <error_message> |

        And I submit the balance transfer request
        Then the request should fail with field "<error_message>" error

        Examples:
            | amount | amount_type | reference | reference_key | error_message                              |
            | -10.0  | FLAT        | Test      | reference_key | amount must be greater than or equal to 1  |
            | 1.0    | INVALID     | Test      | reference_key | amount type must be either FLAT or PERCENT |
            | 1.0    | FLAT        | Test      |               | reference key is required                  |
            | 10.0   | FLAT        |           | reference_key | reference is required                      |

