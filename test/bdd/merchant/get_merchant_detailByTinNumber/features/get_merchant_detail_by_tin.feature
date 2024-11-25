Feature: Get the merchant detail
    As a  User
            I want to Get The the merchant detail
                So that I can have detail information about the merchant

    Background:
        Given a merchant has been registered in the system:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

            And a partner merchant has been registered in the system:
                | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number  | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
                | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | TIN67890234 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
            And I am logged in as a merchant user
            And I have the "get-merchant-detail-by-tin-number" permission

                # Scenario to get mercnaht detail information
    Scenario: Get The merchant detail informaiton
        When the user sends get merchant detail request "sewasew multi midia"
        Then the user should get the merchant detail information