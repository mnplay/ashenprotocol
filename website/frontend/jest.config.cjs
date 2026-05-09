module.exports = {
  testEnvironment: 'jsdom',
  rootDir: 'js',
  testMatch: ['<rootDir>/modules/__tests__/**/*.test.js'],
  moduleDirectories: ['node_modules', 'js'],
  transform: {},
  // ES modules support
  transformIgnorePatterns: [],
};
