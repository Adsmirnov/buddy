/** @type {import('next').NextConfig} */
const nextConfig = {
  // The Go service serves the exported build from one loopback origin.
  output: 'export',
  reactStrictMode: true,
};

export default nextConfig;
