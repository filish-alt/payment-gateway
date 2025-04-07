Feature: Retrieve List of Merchant Payment Keys  
  As a merchant  
  I want to retrieve a list of merchant payment keys  
  So that I can access information about multiple merchant payment keys  

  Background: 
    Given a merchant has been registered in the system:
      | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 0123456789 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback | 
    And there are a list of payment methods:
      | name      | label     | logo      | web_support | bill_support | recurring_support | payout_support | status | require_payment_initiation | require_account |
      | CBE       | CBE       | cbe.logo  | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |
      | ENAT_BANK | ENAT_BANK | enat.logo | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |
      | TELE_BIRR | TELE_BIRR | tele.logo | YES         | YES          | YES               | YES            | ACTIVE | YES                        | YES             |        
    And I am logged in as a merchant user  
    And I have the "list-merchant-payment-keys" permission  

  Scenario: Successfully retrieve a list of merchant payment keys  
    And a merchant has the following registered merchant payment keys:
      | client_id                        | status   | 
      | 3f1d6c128a5e4c2987bd0c8a56c3d882 | INACTIVE | 
      | a8e4b7d35c6f4f8b90d12a7e9a88d64b | ACTIVE   | 
      | d41b59e61f5c4b6b82e391b6a728b975 | INACTIVE | 
    When I send a request to retrieve the list of merchant payment keys  
    Then I should receive a list of merchant payment keys 