# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # RFC 9457 Problem Details
      class ProblemDetails < MicrosoftKiotaAbstractions::ApiError
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Why the request was refused: one value of the error catalog, on every problem
        def code
          @backing_store.get("code")
        end

        def code=(value)
          @backing_store.set("code", value)
        end

        # Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`)
        def debug
          @backing_store.get("debug")
        end

        def debug=(value)
          @backing_store.set("debug", value)
        end

        # A human-readable explanation specific to this occurrence
        def detail
          @backing_store.get("detail")
        end

        def detail=(value)
          @backing_store.set("detail", value)
        end

        # Each field of the request body the problem is about, with why; empty or absent when the problem is about no field
        def errors
          @backing_store.get("errors")
        end

        def errors=(value)
          @backing_store.set("errors", value)
        end

        # A URI reference that identifies the specific occurrence
        def instance
          @backing_store.get("instance")
        end

        def instance=(value)
          @backing_store.set("instance", value)
        end

        # The Key rotation whose overlap refused a new one (a 409, ADR 0344): when it started and until when its previous key is accepted
        def key_rotation
          @backing_store.get("keyRotation")
        end

        def key_rotation=(value)
          @backing_store.set("keyRotation", value)
        end

        # When the next request of the kind a 429 refused will be accepted; sent only by the Sign-upaddress wait of a verification mail request (ADR 0223)
        def next_request_at
          @backing_store.get("nextRequestAt")
        end

        def next_request_at=(value)
          @backing_store.set("nextRequestAt", value)
        end

        # Seconds to wait before retrying; set on a 429 so a client that only sees the body can show the wait
        def retry_after
          @backing_store.get("retryAfter")
        end

        def retry_after=(value)
          @backing_store.set("retryAfter", value)
        end

        # The versions of the API this instance serves, oldest first, sent only by `unknown_api_version`(ADR 0222): what the client can name in `Sphericon-Version` instead
        def served_versions
          @backing_store.get("servedVersions")
        end

        def served_versions=(value)
          @backing_store.set("servedVersions", value)
        end

        # HTTP status code
        def status
          @backing_store.get("status")
        end

        def status=(value)
          @backing_store.set("status", value)
        end

        # A short, human-readable summary of the problem type
        def title
          @backing_store.get("title")
        end

        def title=(value)
          @backing_store.set("title", value)
        end

        # A URI reference that identifies the problem type
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # A removal refused because live work still uses the row (a 409, ADR 0049): the rows thatuse it, never empty
        def used_by
          @backing_store.get("usedBy")
        end

        def used_by=(value)
          @backing_store.set("usedBy", value)
        end

        # How the person stopped, sent by `unsubscribe_not_liftable`: the `via` of the opt-out that stands, a value of `OptOutVia` of the consent contracts
        def via
          @backing_store.get("via")
        end

        def via=(value)
          @backing_store.set("via", value)
        end

        # A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, eachhanded over or deleted first; empty when the refusal is another rule's
        def workspaces
          @backing_store.get("workspaces")
        end

        def workspaces=(value)
          @backing_store.set("workspaces", value)
        end

        # Instantiates a new ProblemDetails and sets the default values.
        # @return a void
        def initialize
          super
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a problem_details
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ProblemDetails.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          super.merge(
            "code" => ->(n) { @backing_store.set("code", n.get_enum_value(Sphericon::Generated::Models::ProblemCode)) },
            "debug" => ->(n) { @backing_store.set("debug", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProblemDebug.create_from_discriminator_value(pn) })) },
            "detail" => ->(n) { @backing_store.set("detail", n.get_string_value) },
            "errors" => ->(n) { @backing_store.set("errors", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::FieldProblem.create_from_discriminator_value(pn) })) },
            "instance" => ->(n) { @backing_store.set("instance", n.get_string_value) },
            "keyRotation" => ->(n) { @backing_store.set("keyRotation", n.get_object_value(->(pn) { Sphericon::Generated::Models::KeyRotationRefusal.create_from_discriminator_value(pn) })) },
            "nextRequestAt" => ->(n) { @backing_store.set("nextRequestAt", n.get_date_time_value) },
            "retryAfter" => ->(n) { @backing_store.set("retryAfter", n.get_number_value) },
            "servedVersions" => ->(n) { @backing_store.set("servedVersions", n.get_collection_of_enum_values(Sphericon::Generated::Models::ApiVersion)) },
            "status" => ->(n) { @backing_store.set("status", n.get_number_value) },
            "title" => ->(n) { @backing_store.set("title", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_string_value) },
            "usedBy" => ->(n) { @backing_store.set("usedBy", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::UsedBy.create_from_discriminator_value(pn) })) },
            "via" => ->(n) { @backing_store.set("via", n.get_string_value) },
            "workspaces" => ->(n) { @backing_store.set("workspaces", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SoleOwnedWorkspace.create_from_discriminator_value(pn) })) }
          )
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          super
          writer.write_enum_value("code", @backing_store.get("code"))
          writer.write_object_value("debug", @backing_store.get("debug"))
          writer.write_string_value("detail", @backing_store.get("detail"))
          writer.write_collection_of_object_values("errors", @backing_store.get("errors"))
          writer.write_string_value("instance", @backing_store.get("instance"))
          writer.write_object_value("keyRotation", @backing_store.get("keyRotation"))
          writer.write_date_time_value("nextRequestAt", @backing_store.get("nextRequestAt"))
          writer.write_number_value("retryAfter", @backing_store.get("retryAfter"))
          writer.write_collection_of_enum_values("servedVersions", @backing_store.get("servedVersions"))
          writer.write_number_value("status", @backing_store.get("status"))
          writer.write_string_value("title", @backing_store.get("title"))
          writer.write_string_value("type", @backing_store.get("type"))
          writer.write_collection_of_object_values("usedBy", @backing_store.get("usedBy"))
          writer.write_string_value("via", @backing_store.get("via"))
          writer.write_collection_of_object_values("workspaces", @backing_store.get("workspaces"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
