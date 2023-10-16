Feature: Creating Product Price Configuration
  As A Merchant
  I want to register a discount
  SO That User Can get Access to my services
    Background:
        Given the merchant has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
    @hapy
    Scenario: creating discounts successfully
        And the merchant needs to create discount with the following details:
          | discount_code | max_redemption | max_redemption_per_user |  duration  | number_of_cycles | amount_off | currency |
          | Seifuebs@2f   | 50             | 1                       |  repeating | 2                | 25         | ETB         |
        When merchant send create discount request
        Then the discount must be created successfully