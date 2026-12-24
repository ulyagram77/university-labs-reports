import secrets
from datetime import datetime
from urllib.parse import quote, unquote, urlsplit

from selenium import webdriver
from selenium.common.exceptions import TimeoutException
from selenium.webdriver.support import expected_conditions as ec
from selenium.webdriver.support.ui import WebDriverWait


def element(driver, selector):
    locator = ("css selector", selector)
    return WebDriverWait(driver, 12).until(
        ec.element_to_be_clickable(locator))


def google(driver):
    name = "Кирило Ульянов"
    driver.get("https://www.google.com.ua/")
    for button in driver.find_elements("id", "W0wltc"):
        if button.is_displayed():
            button.click()
    field = element(driver, "[name=q]")
    field.send_keys(name)
    field.send_keys(webdriver.Keys.ESCAPE)
    next(b for b in driver.find_elements("name", "btnK")
         if b.is_displayed()).click()
    WebDriverWait(driver, 12).until(
        lambda d: "/search?" in d.current_url
        or "/sorry/" in d.current_url)
    source = driver.page_source
    print("Name in HTML:", name in source)
    if "/sorry/" in driver.current_url:
        print("Google requires verification")
        return False
    return name in source


def yahoo(driver):
    birthday = datetime.strptime(input("DD.MM.YYYY: "), "%d.%m.%Y")
    driver.get("https://www.yahoo.com/")
    element(driver, "#ybarAccountProfile, a[href^='https://login.yahoo.com']").click()
    driver.switch_to.window(driver.window_handles[-1])
    element(driver, "#createacc, a[href*='/account/create']").click()
    data = {
        "firstName": "Кирило",
        "lastName": "Ульянов",
        "userId": "testselenium2022",
        "password": "Aa7!" + secrets.token_urlsafe(12),
    }
    for key, value in data.items():
        element(driver, f"#usernamereg-{key}, #reg-{key}").send_keys(value)
    if driver.find_elements("name", "mm"):
        element(driver, "[name=mm]").send_keys(birthday.strftime("%m"))
        element(driver, "[name=dd]").send_keys(birthday.strftime("%d"))
    element(driver, "#usernamereg-birthYear, [name=yyyy]").send_keys(
        str(birthday.year))
    button = driver.find_element("css selector", "[name=signup], #reg-submit-button")
    if button.is_enabled():
        button.click()
    try:
        WebDriverWait(driver, 6).until(ec.staleness_of(button))
    except TimeoutException:
        pass
    source = driver.page_source.casefold()
    found = "secure" in source or "захищене" in source
    print("Secure in HTML:", found)
    return found and not driver.find_elements("name", "userId")


forbidden = ("?", "#", "File:", "Wikipedia:", "Template:", "Talk:",
             "Portal:", "Special:", "Help:", "(disambiguation)")


def wiki(driver):
    article = input("Article: ").strip().replace(" ", "_")
    driver.get("https://en.wikipedia.org/wiki/" + quote(article))
    history = set()
    for step in range(101):
        title = element(driver, "#firstHeading").text
        print(step, title)
        history.add(unquote(driver.current_url))
        if "philosophy" in title.casefold():
            return True
        if step == 100:
            return False
        selector = ".mw-parser-output > p a, .mw-parser-output > section > p a"
        for link in driver.find_elements("css selector", selector):
            if not link.get_dom_attribute("href"):
                continue
            url = unquote(link.get_attribute("href"))
            if urlsplit(url).netloc != "en.wikipedia.org":
                continue
            if not urlsplit(url).path.startswith("/wiki/"):
                continue
            if url in history or any(s in url for s in forbidden):
                continue
            if link.is_displayed():
                history.add(url)
                link.click()
                break
        else:
            return False


if __name__ == "__main__":
    tasks = {"1": google, "2": yahoo, "3": wiki}
    task = tasks[input("1 Google, 2 Yahoo, 3 Wikipedia: ")]
    with webdriver.Chrome() as browser:
        print(task(browser))
