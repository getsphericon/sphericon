package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * An event tracked for the contact or its visitors
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactExportEvent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactExportEvent} and sets the default values.
     */
    public ContactExportEvent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactExportEvent}
     */
    @jakarta.annotation.Nonnull
    public static ContactExportEvent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactExportEvent();
    }
    /**
     * Gets the action property value. Event action
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAction() {
        return this.backingStore.get("action");
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backfill property value. Whether the event was loaded as history rather than tracked live
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getBackfill() {
        return this.backingStore.get("backfill");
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
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the email property value. Email address associated with the event
     * @return a {@link ContactExportEventEmail}
     */
    @jakarta.annotation.Nullable
    public ContactExportEventEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("backfill", (n) -> { this.setBackfill(n.getBooleanValue()); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(ContactExportEventEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(ContactExportEventPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("properties", (n) -> { this.setProperties(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("sourceId", (n) -> { this.setSourceId(n.getObjectValue(ContactExportEventSourceId::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getStringValue()); });
        deserializerMap.put("visitorId", (n) -> { this.setVisitorId(n.getObjectValue(ContactExportEventVisitorId::createFromDiscriminatorValue)); });
        deserializerMap.put("visitorNamespace", (n) -> { this.setVisitorNamespace(n.getObjectValue(ContactExportEventVisitorNamespace::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the occurredAt property value. When the event happened: the time the source gave, or when it was published if it gave none
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the phone property value. Phone number associated with the event
     * @return a {@link ContactExportEventPhone}
     */
    @jakarta.annotation.Nullable
    public ContactExportEventPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the properties property value. Event properties
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getProperties() {
        return this.backingStore.get("properties");
    }
    /**
     * Gets the sourceId property value. Source identifier
     * @return a {@link ContactExportEventSourceId}
     */
    @jakarta.annotation.Nullable
    public ContactExportEventSourceId getSourceId() {
        return this.backingStore.get("sourceId");
    }
    /**
     * Gets the subjectId property value. Canonical subject identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSubjectId() {
        return this.backingStore.get("subjectId");
    }
    /**
     * Gets the visitorId property value. Visitor id the event was tracked under
     * @return a {@link ContactExportEventVisitorId}
     */
    @jakarta.annotation.Nullable
    public ContactExportEventVisitorId getVisitorId() {
        return this.backingStore.get("visitorId");
    }
    /**
     * Gets the visitorNamespace property value. The namespace of that visitor id; null when the event has no visitor
     * @return a {@link ContactExportEventVisitorNamespace}
     */
    @jakarta.annotation.Nullable
    public ContactExportEventVisitorNamespace getVisitorNamespace() {
        return this.backingStore.get("visitorNamespace");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("action", this.getAction());
        writer.writeBooleanValue("backfill", this.getBackfill());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeStringValue("id", this.getId());
        writer.writeOffsetDateTimeValue("occurredAt", this.getOccurredAt());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeObjectValue("properties", this.getProperties());
        writer.writeObjectValue("sourceId", this.getSourceId());
        writer.writeStringValue("subjectId", this.getSubjectId());
        writer.writeObjectValue("visitorId", this.getVisitorId());
        writer.writeObjectValue("visitorNamespace", this.getVisitorNamespace());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. Event action
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("action", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backfill property value. Whether the event was loaded as history rather than tracked live
     * @param value Value to set for the backfill property.
     */
    public void setBackfill(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("backfill", value);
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
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the email property value. Email address associated with the event
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final ContactExportEventEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the occurredAt property value. When the event happened: the time the source gave, or when it was published if it gave none
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the phone property value. Phone number associated with the event
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final ContactExportEventPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the properties property value. Event properties
     * @param value Value to set for the properties property.
     */
    public void setProperties(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("properties", value);
    }
    /**
     * Sets the sourceId property value. Source identifier
     * @param value Value to set for the sourceId property.
     */
    public void setSourceId(@jakarta.annotation.Nullable final ContactExportEventSourceId value) {
        this.backingStore.set("sourceId", value);
    }
    /**
     * Sets the subjectId property value. Canonical subject identifier
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Sets the visitorId property value. Visitor id the event was tracked under
     * @param value Value to set for the visitorId property.
     */
    public void setVisitorId(@jakarta.annotation.Nullable final ContactExportEventVisitorId value) {
        this.backingStore.set("visitorId", value);
    }
    /**
     * Sets the visitorNamespace property value. The namespace of that visitor id; null when the event has no visitor
     * @param value Value to set for the visitorNamespace property.
     */
    public void setVisitorNamespace(@jakarta.annotation.Nullable final ContactExportEventVisitorNamespace value) {
        this.backingStore.set("visitorNamespace", value);
    }
    /**
     * Composed type wrapper for classes {@link ContactExportEventEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportEventEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportEventEmail} and sets the default values.
         */
        public ContactExportEventEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportEventEmail}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportEventEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportEventEmail result = new ContactExportEventEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportEventEmailMember1(new ContactExportEventEmailMember1());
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
         * Gets the ContactExportEvent_emailMember1 property value. Composed type representation for type {@link ContactExportEventEmailMember1}
         * @return a {@link ContactExportEventEmailMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportEventEmailMember1 getContactExportEventEmailMember1() {
            return this.backingStore.get("contactExportEventEmailMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportEventEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportEventEmailMember1());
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
                writer.writeObjectValue(null, this.getContactExportEventEmailMember1());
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
         * Sets the ContactExportEvent_emailMember1 property value. Composed type representation for type {@link ContactExportEventEmailMember1}
         * @param value Value to set for the ContactExportEvent_emailMember1 property.
         */
        public void setContactExportEventEmailMember1(@jakarta.annotation.Nullable final ContactExportEventEmailMember1 value) {
            this.backingStore.set("contactExportEventEmailMember1", value);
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
     * Composed type wrapper for classes {@link ContactExportEventPhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportEventPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportEventPhone} and sets the default values.
         */
        public ContactExportEventPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportEventPhone}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportEventPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportEventPhone result = new ContactExportEventPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportEventPhoneMember1(new ContactExportEventPhoneMember1());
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
         * Gets the ContactExportEvent_phoneMember1 property value. Composed type representation for type {@link ContactExportEventPhoneMember1}
         * @return a {@link ContactExportEventPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportEventPhoneMember1 getContactExportEventPhoneMember1() {
            return this.backingStore.get("contactExportEventPhoneMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportEventPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportEventPhoneMember1());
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
                writer.writeObjectValue(null, this.getContactExportEventPhoneMember1());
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
         * Sets the ContactExportEvent_phoneMember1 property value. Composed type representation for type {@link ContactExportEventPhoneMember1}
         * @param value Value to set for the ContactExportEvent_phoneMember1 property.
         */
        public void setContactExportEventPhoneMember1(@jakarta.annotation.Nullable final ContactExportEventPhoneMember1 value) {
            this.backingStore.set("contactExportEventPhoneMember1", value);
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
     * Composed type wrapper for classes {@link ContactExportEventSourceIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportEventSourceId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportEventSourceId} and sets the default values.
         */
        public ContactExportEventSourceId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportEventSourceId}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportEventSourceId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportEventSourceId result = new ContactExportEventSourceId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportEventSourceIdMember1(new ContactExportEventSourceIdMember1());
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
         * Gets the ContactExportEvent_sourceIdMember1 property value. Composed type representation for type {@link ContactExportEventSourceIdMember1}
         * @return a {@link ContactExportEventSourceIdMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportEventSourceIdMember1 getContactExportEventSourceIdMember1() {
            return this.backingStore.get("contactExportEventSourceIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportEventSourceIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportEventSourceIdMember1());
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
                writer.writeObjectValue(null, this.getContactExportEventSourceIdMember1());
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
         * Sets the ContactExportEvent_sourceIdMember1 property value. Composed type representation for type {@link ContactExportEventSourceIdMember1}
         * @param value Value to set for the ContactExportEvent_sourceIdMember1 property.
         */
        public void setContactExportEventSourceIdMember1(@jakarta.annotation.Nullable final ContactExportEventSourceIdMember1 value) {
            this.backingStore.set("contactExportEventSourceIdMember1", value);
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
     * Composed type wrapper for classes {@link ContactExportEventVisitorIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportEventVisitorId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportEventVisitorId} and sets the default values.
         */
        public ContactExportEventVisitorId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportEventVisitorId}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportEventVisitorId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportEventVisitorId result = new ContactExportEventVisitorId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportEventVisitorIdMember1(new ContactExportEventVisitorIdMember1());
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
         * Gets the ContactExportEvent_visitorIdMember1 property value. Composed type representation for type {@link ContactExportEventVisitorIdMember1}
         * @return a {@link ContactExportEventVisitorIdMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportEventVisitorIdMember1 getContactExportEventVisitorIdMember1() {
            return this.backingStore.get("contactExportEventVisitorIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportEventVisitorIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportEventVisitorIdMember1());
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
                writer.writeObjectValue(null, this.getContactExportEventVisitorIdMember1());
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
         * Sets the ContactExportEvent_visitorIdMember1 property value. Composed type representation for type {@link ContactExportEventVisitorIdMember1}
         * @param value Value to set for the ContactExportEvent_visitorIdMember1 property.
         */
        public void setContactExportEventVisitorIdMember1(@jakarta.annotation.Nullable final ContactExportEventVisitorIdMember1 value) {
            this.backingStore.set("contactExportEventVisitorIdMember1", value);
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
     * Composed type wrapper for classes {@link ContactExportEventVisitorNamespaceMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactExportEventVisitorNamespace implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactExportEventVisitorNamespace} and sets the default values.
         */
        public ContactExportEventVisitorNamespace() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactExportEventVisitorNamespace}
         */
        @jakarta.annotation.Nonnull
        public static ContactExportEventVisitorNamespace createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactExportEventVisitorNamespace result = new ContactExportEventVisitorNamespace();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactExportEventVisitorNamespaceMember1(new ContactExportEventVisitorNamespaceMember1());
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
         * Gets the ContactExportEvent_visitorNamespaceMember1 property value. Composed type representation for type {@link ContactExportEventVisitorNamespaceMember1}
         * @return a {@link ContactExportEventVisitorNamespaceMember1}
         */
        @jakarta.annotation.Nullable
        public ContactExportEventVisitorNamespaceMember1 getContactExportEventVisitorNamespaceMember1() {
            return this.backingStore.get("contactExportEventVisitorNamespaceMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactExportEventVisitorNamespaceMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactExportEventVisitorNamespaceMember1());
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
                writer.writeObjectValue(null, this.getContactExportEventVisitorNamespaceMember1());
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
         * Sets the ContactExportEvent_visitorNamespaceMember1 property value. Composed type representation for type {@link ContactExportEventVisitorNamespaceMember1}
         * @param value Value to set for the ContactExportEvent_visitorNamespaceMember1 property.
         */
        public void setContactExportEventVisitorNamespaceMember1(@jakarta.annotation.Nullable final ContactExportEventVisitorNamespaceMember1 value) {
            this.backingStore.set("contactExportEventVisitorNamespaceMember1", value);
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
