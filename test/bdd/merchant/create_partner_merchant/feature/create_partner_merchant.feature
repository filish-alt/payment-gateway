Feature: Initializa new payment
    As a user
    I want to add my partner merchant
    So that I can work and split payment with them

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "create-partner-merchant" permission
    @create_partner_merchant-successfully
    Scenario: Create partner merchant successfully
        When I create a partner merchant with the following details:
            | name                | email            | phone_number | address      | merchant_name               | amount | amount_type | third_party_id             | payment_delay_interval | tin_number  |
            | sewasew multi midia | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     | 12345676890 |
        Then I should see a success message
    @create_partner_merchant-successfully
    Scenario: Create partner merchant successfully from existing merchant
        When I create a partner merchant from existing merchant:
            | amount | amount_type | third_party_id             | payment_delay_interval |
            | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     |
        Then I should see a success message
    @create_partner_merchant_failed-missing-required-fields
    Scenario: Create partner merchant failed
        When I create a partner merchant with the following details:
            | name   | email   | phone_number   | address   | merchant_name   | amount   | amount_type   | third_party_id   | payment_delay_interval   | tin_number   |
            | <name> | <email> | <phone_number> | <address> | <merchant_name> | <amount> | <amount_type> | <third_party_id> | <payment_delay_interval> | <tin_number> |
        Then the system should display error "<message>"
        Examples:
            | name                | email            | phone_number | address      | merchant_name               | amount | amount_type | third_party_id             | payment_delay_interval | tin_number       | message                                       |
            |                     | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     | tin_number12341  | name is required                              |
            | abebe               | john             | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     | tin_number12343  | invalid email provided                        |
            | sewasew multi midia |                  | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     | tin_number12345  | email is required                             |
            | sewasew multi midia | john@example.com |              | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     | tin_number12347  | phone number is required                      |
            | sewasew multi midia | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 0      | FLAT        | 11234567889099867564323456 | 2h                     | tin_number12349  | value must be greater than or equal to 1      |
            | sewasew multi midia | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   |             | 11234567889099867564323456 | 2h                     | tin_number123411 | amount type is required                       |
            | sewasew multi midia | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | Invalid     | 11234567889099867564323456 | 2h                     | tin_number123412 | amount type must be either FLAT or PERCENTAGE |
            | sewasew multi midia | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        |                            | 2h                     | tin_number123413 | third-party-id is required                    |
            | sewasew multi midia | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        | 11234567889099867564323456 |                        | tin_number123414 | payment delay-interval is required            |
            | sewasew multi midia | john@example.com | 251955555555 | 251955555555 | Bole, Addis Ababa, Ethiopia | 10.0   | FLAT        | 11234567889099867564323456 | 2h                     |                  | TIN-number is required                        |
