Feature: Confirm Wallet Payment
    As a registered user
            I want to confirm a payment using my wallet and secure PIN
                So that I can complete my transaction safely and efficiently

    Background:
        Given a merchant is already registered in the system with the following details:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
            And I have a valid user account secured with PIN "1357"

    @Passed
    Scenario: Successfully confirm wallet payment using correct PIN
        Given I have filled in the wallet payment request with the following information:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         | full_name    | phone_number | email           |
            | 100    | ETB      | sewasew multi media | 123123      | https://example.com/return | https://example.com/callback | PENDING | NO         | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
            And my Inverse wallet account has a balance of "1000"
            And I have selected the Inverse payment method
            And I have entered the user wallet PIN "1357"
        When I send a request to confirm the wallet payment
        Then the wallet payment should be confirmed successfully
            And the payment status should be updated to "SUCCEEDED"

    @Failed
    Scenario: User cannot confirm wallet payment without PIN
        Given I have filled in the wallet payment request with the following information:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         | full_name    | phone_number | email           |
            | 100    | ETB      | sewasew multi media | 123126      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
            And my Inverse wallet account has a balance of "1000"
            And I have selected the Inverse payment method
            And I have entered the user wallet PIN ""
        When I send a request to confirm the wallet payment
        Then The wallet payment request should be Failed
            And I should get error message "PIN is required in request body"

    @Failed
    Scenario: User cannot confirm wallet payment with invalid PIN
        Given I have filled in the wallet payment request with the following information:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         | full_name    | phone_number | email           |
            | 100    | ETB      | sewasew multi media | 123127      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
            And my Inverse wallet account has a balance of "1000"
            And I have selected the Inverse payment method
            And I have entered the user wallet PIN "1479"
        When I send a request to confirm the wallet payment
        Then The wallet payment request should fail with status Unauthorized
            And I should see an error message that contains "Invalid PIN"

    @Failed
    Scenario: User cannot confirm wallet payment with insuffiecient balance
        Given I have filled in the wallet payment request with the following information:
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status  | split_bill | description         | full_name    | phone_number | email           |
            | 2000   | ETB      | sewasew multi media | 123127      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
            And my Inverse wallet account has a balance of "1000"
            And I have selected the Inverse payment method
            And I have entered the user wallet PIN "1357"
        When I send a request to confirm the wallet payment
        Then The wallet payment request should be Failed
            And I should get error message "user does not have sufficient balance"
