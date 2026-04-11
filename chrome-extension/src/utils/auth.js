export const storeJWT = (token) => {
    chrome.storage.local.set({ jwt: token });
};
