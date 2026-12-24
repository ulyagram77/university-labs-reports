import unittest

from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.support import expected_conditions as EC
from selenium.webdriver.support.ui import WebDriverWait


class WebFormTest(unittest.TestCase):
    def test_submit_form(self):
        options = webdriver.ChromeOptions()
        options.add_argument("--headless")
        options.add_argument("--window-size=1440,1200")
        driver = webdriver.Chrome(options=options)
        self.addCleanup(driver.quit)

        url = "https://www.selenium.dev/selenium/web/web-form.html"
        driver.get(url)
        self.assertEqual(driver.title, "Web form")

        field = driver.find_element(By.NAME, "my-text")
        field.send_keys("Selenium")
        self.assertEqual(field.get_property("value"), "Selenium")
        wait = WebDriverWait(driver, 10)
        button = (By.CSS_SELECTOR, "button[type=submit]")
        submit = wait.until(EC.element_to_be_clickable(button))
        submit.click()

        message = wait.until(
            EC.visibility_of_element_located((By.ID, "message"))
        )
        self.assertEqual(message.text, "Received!")


if __name__ == "__main__":
    unittest.main(verbosity=2)
