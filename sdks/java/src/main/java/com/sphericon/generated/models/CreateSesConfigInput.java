package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * SES credentials as a create writes them: its secrets are required
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateSesConfigInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateSesConfigInput} and sets the default values.
     */
    public CreateSesConfigInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateSesConfigInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateSesConfigInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateSesConfigInput();
    }
    /**
     * Gets the accessKeyId property value. The access key ID; an update takes blank as keeping the stored one, a create requires it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAccessKeyId() {
        return this.backingStore.get("accessKeyId");
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the configurationSet property value. The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account&apos;s default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
     * @return a {@link SesConfigurationSetName}
     */
    @jakarta.annotation.Nullable
    public SesConfigurationSetName getConfigurationSet() {
        return this.backingStore.get("configurationSet");
    }
    /**
     * Gets the endpoint property value. Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
     * @return a {@link CreateSesConfigInputEndpoint}
     */
    @jakarta.annotation.Nullable
    public CreateSesConfigInputEndpoint getEndpoint() {
        return this.backingStore.get("endpoint");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("accessKeyId", (n) -> { this.setAccessKeyId(n.getStringValue()); });
        deserializerMap.put("configurationSet", (n) -> { this.setConfigurationSet(n.getObjectValue(SesConfigurationSetName::createFromDiscriminatorValue)); });
        deserializerMap.put("endpoint", (n) -> { this.setEndpoint(n.getObjectValue(CreateSesConfigInputEndpoint::createFromDiscriminatorValue)); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("fromName", (n) -> { this.setFromName(n.getObjectValue(CreateSesConfigInputFromName::createFromDiscriminatorValue)); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(CreateSesConfigInputKind::forValue)); });
        deserializerMap.put("region", (n) -> { this.setRegion(n.getStringValue()); });
        deserializerMap.put("secretAccessKey", (n) -> { this.setSecretAccessKey(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. The from property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the fromName property value. The fromName property
     * @return a {@link CreateSesConfigInputFromName}
     */
    @jakarta.annotation.Nullable
    public CreateSesConfigInputFromName getFromName() {
        return this.backingStore.get("fromName");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link CreateSesConfigInputKind}
     */
    @jakarta.annotation.Nullable
    public CreateSesConfigInputKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the region property value. The region it sends from
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRegion() {
        return this.backingStore.get("region");
    }
    /**
     * Gets the secretAccessKey property value. The secret access key; an update takes blank as keeping the stored one, a create requires it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecretAccessKey() {
        return this.backingStore.get("secretAccessKey");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("accessKeyId", this.getAccessKeyId());
        writer.writeObjectValue("configurationSet", this.getConfigurationSet());
        writer.writeObjectValue("endpoint", this.getEndpoint());
        writer.writeStringValue("from", this.getFrom());
        writer.writeObjectValue("fromName", this.getFromName());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeStringValue("region", this.getRegion());
        writer.writeStringValue("secretAccessKey", this.getSecretAccessKey());
    }
    /**
     * Sets the accessKeyId property value. The access key ID; an update takes blank as keeping the stored one, a create requires it
     * @param value Value to set for the accessKeyId property.
     */
    public void setAccessKeyId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("accessKeyId", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the configurationSet property value. The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account&apos;s default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
     * @param value Value to set for the configurationSet property.
     */
    public void setConfigurationSet(@jakarta.annotation.Nullable final SesConfigurationSetName value) {
        this.backingStore.set("configurationSet", value);
    }
    /**
     * Sets the endpoint property value. Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
     * @param value Value to set for the endpoint property.
     */
    public void setEndpoint(@jakarta.annotation.Nullable final CreateSesConfigInputEndpoint value) {
        this.backingStore.set("endpoint", value);
    }
    /**
     * Sets the from property value. The from property
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the fromName property value. The fromName property
     * @param value Value to set for the fromName property.
     */
    public void setFromName(@jakarta.annotation.Nullable final CreateSesConfigInputFromName value) {
        this.backingStore.set("fromName", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final CreateSesConfigInputKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the region property value. The region it sends from
     * @param value Value to set for the region property.
     */
    public void setRegion(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("region", value);
    }
    /**
     * Sets the secretAccessKey property value. The secret access key; an update takes blank as keeping the stored one, a create requires it
     * @param value Value to set for the secretAccessKey property.
     */
    public void setSecretAccessKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secretAccessKey", value);
    }
    /**
     * Composed type wrapper for classes {@link CreateSesConfigInputEndpointMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateSesConfigInputEndpoint implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateSesConfigInputEndpoint} and sets the default values.
         */
        public CreateSesConfigInputEndpoint() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateSesConfigInputEndpoint}
         */
        @jakarta.annotation.Nonnull
        public static CreateSesConfigInputEndpoint createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateSesConfigInputEndpoint result = new CreateSesConfigInputEndpoint();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCreateSesConfigInputEndpointMember1(new CreateSesConfigInputEndpointMember1());
            }
            return result;
        }
        /**
         * Gets the backingStore property value. Stores model information.
         * @return a {@link BackingStore}
         */
        @jakarta.annotation.Nonnull
        public BackingStore getBackingStore() {
            return this.backingStore;
        }
        /**
         * Gets the CreateSesConfigInput_endpointMember1 property value. Composed type representation for type {@link CreateSesConfigInputEndpointMember1}
         * @return a {@link CreateSesConfigInputEndpointMember1}
         */
        @jakarta.annotation.Nullable
        public CreateSesConfigInputEndpointMember1 getCreateSesConfigInputEndpointMember1() {
            return this.backingStore.get("createSesConfigInputEndpointMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCreateSesConfigInputEndpointMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateSesConfigInputEndpointMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getCreateSesConfigInputEndpointMember1());
            }
        }
        /**
         * Sets the backingStore property value. Stores model information.
         * @param value Value to set for the backingStore property.
         */
        public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
            Objects.requireNonNull(value);
            this.backingStore = value;
        }
        /**
         * Sets the CreateSesConfigInput_endpointMember1 property value. Composed type representation for type {@link CreateSesConfigInputEndpointMember1}
         * @param value Value to set for the CreateSesConfigInput_endpointMember1 property.
         */
        public void setCreateSesConfigInputEndpointMember1(@jakarta.annotation.Nullable final CreateSesConfigInputEndpointMember1 value) {
            this.backingStore.set("createSesConfigInputEndpointMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link CreateSesConfigInputFromNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateSesConfigInputFromName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateSesConfigInputFromName} and sets the default values.
         */
        public CreateSesConfigInputFromName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateSesConfigInputFromName}
         */
        @jakarta.annotation.Nonnull
        public static CreateSesConfigInputFromName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateSesConfigInputFromName result = new CreateSesConfigInputFromName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCreateSesConfigInputFromNameMember1(new CreateSesConfigInputFromNameMember1());
            }
            return result;
        }
        /**
         * Gets the backingStore property value. Stores model information.
         * @return a {@link BackingStore}
         */
        @jakarta.annotation.Nonnull
        public BackingStore getBackingStore() {
            return this.backingStore;
        }
        /**
         * Gets the CreateSesConfigInput_fromNameMember1 property value. Composed type representation for type {@link CreateSesConfigInputFromNameMember1}
         * @return a {@link CreateSesConfigInputFromNameMember1}
         */
        @jakarta.annotation.Nullable
        public CreateSesConfigInputFromNameMember1 getCreateSesConfigInputFromNameMember1() {
            return this.backingStore.get("createSesConfigInputFromNameMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCreateSesConfigInputFromNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateSesConfigInputFromNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getCreateSesConfigInputFromNameMember1());
            }
        }
        /**
         * Sets the backingStore property value. Stores model information.
         * @param value Value to set for the backingStore property.
         */
        public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
            Objects.requireNonNull(value);
            this.backingStore = value;
        }
        /**
         * Sets the CreateSesConfigInput_fromNameMember1 property value. Composed type representation for type {@link CreateSesConfigInputFromNameMember1}
         * @param value Value to set for the CreateSesConfigInput_fromNameMember1 property.
         */
        public void setCreateSesConfigInputFromNameMember1(@jakarta.annotation.Nullable final CreateSesConfigInputFromNameMember1 value) {
            this.backingStore.set("createSesConfigInputFromNameMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}
