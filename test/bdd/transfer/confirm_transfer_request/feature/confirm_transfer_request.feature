Feature: Initiate Transfer request
    As a user
            I want to create transfer requests
                So that I can send money to recipients


    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
            And there are multiple bank options available
                | bank                |
                | TELEBIRR, ENAT_BANK |
            And a registered tranfer is available
                | recipient_name | recipient_account | bank_identifier | transfer_amount | payment_reference | return_url                 | callback_url                 |
                | abebe          | 095315635         | TELEBIRR        | 100             | 766tshdajh        | https://example.com/return | https://example.com/callback |
                | abebe          | 02167t127836137   | ENAT_BANK       | 100             | 784tgruwjegvjhd   | https://example.com/return | https://example.com/callback |
            And I am logged in as a merchant user
            And I have the "confirm-transfer-request" permission

    Scenario: Successfully confirmed transfer request
        Given i wanted to confirm the "TELEBIRR" transfer request
            And i send a request to confirm the transfer request
            And the transfer is successfully processed by the payment provider
        Then the request should be successful

    Scenario: Successfully confirmed transfer request
        Given i wanted to confirm the "ENAT_BANK" transfer request
            And i send a request to confirm the transfer request
        Then the request should be successful

    Scenario: Successfully confirmed transfer request
        Given i wanted to confirm the "TELEBIRR" transfer request
            And i send a request to confirm the transfer request
            And the transfer is failed to be processed by the payment provider
        Then the request should be fail as well






