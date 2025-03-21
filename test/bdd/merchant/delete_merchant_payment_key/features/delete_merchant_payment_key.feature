Feature: Delete Merchant Payment Key
    As a merchant,
    I want to delete an existing merchant payment key
    So that the merchant payment key is no longer available.

    Background:
        Given a merchant has been registered in the system:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And there are a list of payment methods:
            | name      | label     | logo      | web_support | bill_support | recurring_support | payout_support | status | require_payment_initiation | require_account |
            | CBE       | CBE       | cbe.logo  | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |
            | ENAT_BANK | ENAT_BANK | enat.logo | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |
            | TELE_BIRR | TELE_BIRR | tele.logo | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |        
        And I am logged in as a merchant user    
        And I have the "delete-merchant-payment-key" permission
        And I have merchant payment key with the following details:
            | client_id                        | status | 
            | 3f1d6c128a5e4c2987bd0c8a56c3d882 | ACTIVE |                  

    @success
    Scenario: successful delete merchant payment key
        When I send a request to delete the merchant payment key
        Then The merchant payment key should be deleted successfully
