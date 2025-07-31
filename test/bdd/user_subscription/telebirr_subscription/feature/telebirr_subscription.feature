Feature: Subscription Payment with Telebirr
    As Auser
            I want to subscripe to the given subscription plan
                SO That I Can get Access to the service
    Background:
        Given a company has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
            And I am logged in as a merchant user
            And I have the "view-dashboard-overview" permission
    Scenario: checkout to subscripe for a product
            And userinitiateSubscriptionSuccessfully
        When the user chooses to pay with Telebirr
        Then the user should complete the mandate correctly and the mandate status should be processing
            And the user subscription status should be pending


    Scenario: Create Mandate to subscribes with Telebirr payment
        When the user creates mandate with telebirr successfully
            And callBacknotification is sent from Telebirr
        Then the mandate and usersubscriptionpaymentmethod status should be Active
            And the usersubscription status should be processing

    Scenario: Confirm first payment with Telebirr
        When user chooses to pay with Telebirr and completes creating the mandate and first payment is initiated
            And Init transaction callBacknotification is sent successfully
        Then the UserSubscription status should be Active
            And the paymentIntent status should be succeeded
            And the merchant wallet should increment by the amount paid
    Scenario: confirm Querry CallBack with Telebirr
        When user chooses to pay with Telebirr and completes creating the mandate and first payment is initiated
            And DDM Query callBacknotification is sent successfully
        Then the User Mandates paymentProvider-third-party-id status should not be nill