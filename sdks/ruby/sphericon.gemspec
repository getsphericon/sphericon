Gem::Specification.new do |spec|
  spec.name = "sphericon"
  spec.version = "0.1.0"
  spec.summary = "Ruby client for the Sphericon external API"
  spec.authors = ["Sphericon contributors"]
  spec.homepage = "https://github.com/getsphericon/sphericon"
  spec.license = "MIT"
  spec.required_ruby_version = ">= 3.3"
  spec.files = Dir["lib/**/*.rb", "README.md", "LICENSE"]
  spec.require_paths = ["lib"]

  %w[abstractions faraday serialization_form serialization_json serialization_multipart serialization_text].each do |component|
    spec.add_dependency "microsoft_kiota_#{component}", "~> 0.27.0"
  end
end
