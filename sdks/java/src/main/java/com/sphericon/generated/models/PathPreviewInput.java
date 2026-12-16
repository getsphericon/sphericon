package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Choices for walking an Automation version for a Contact.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class PathPreviewInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link PathPreviewInput} and sets the default values.
     */
    public PathPreviewInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link PathPreviewInput}
     */
    @jakarta.annotation.Nonnull
    public static PathPreviewInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new PathPreviewInput();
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
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the eventProperties property value. Sample Trigger Event properties, including the Enrollment key when configured.
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getEventProperties() {
        return this.backingStore.get("eventProperties");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("eventProperties", (n) -> { this.setEventProperties(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("httpSamples", (n) -> { this.setHttpSamples(n.getObjectValue(PreviewHttpSamples::createFromDiscriminatorValue)); });
        deserializerMap.put("version", (n) -> { this.setVersion(n.getEnumValue(PathPreviewVersion::forValue)); });
        deserializerMap.put("waitOutcomes", (n) -> { this.setWaitOutcomes(n.getObjectValue(PreviewWaitOutcomes::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the httpSamples property value. Sample 2xx JSON bodies by HTTP Step name.
     * @return a {@link PreviewHttpSamples}
     */
    @jakarta.annotation.Nullable
    public PreviewHttpSamples getHttpSamples() {
        return this.backingStore.get("httpSamples");
    }
    /**
     * Gets the version property value. The version property
     * @return a {@link PathPreviewVersion}
     */
    @jakarta.annotation.Nullable
    public PathPreviewVersion getVersion() {
        return this.backingStore.get("version");
    }
    /**
     * Gets the waitOutcomes property value. Assumed outcomes by Wait for event Step ID. Unspecified waits time out.
     * @return a {@link PreviewWaitOutcomes}
     */
    @jakarta.annotation.Nullable
    public PreviewWaitOutcomes getWaitOutcomes() {
        return this.backingStore.get("waitOutcomes");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeObjectValue("eventProperties", this.getEventProperties());
        writer.writeObjectValue("httpSamples", this.getHttpSamples());
        writer.writeEnumValue("version", this.getVersion());
        writer.writeObjectValue("waitOutcomes", this.getWaitOutcomes());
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
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the eventProperties property value. Sample Trigger Event properties, including the Enrollment key when configured.
     * @param value Value to set for the eventProperties property.
     */
    public void setEventProperties(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("eventProperties", value);
    }
    /**
     * Sets the httpSamples property value. Sample 2xx JSON bodies by HTTP Step name.
     * @param value Value to set for the httpSamples property.
     */
    public void setHttpSamples(@jakarta.annotation.Nullable final PreviewHttpSamples value) {
        this.backingStore.set("httpSamples", value);
    }
    /**
     * Sets the version property value. The version property
     * @param value Value to set for the version property.
     */
    public void setVersion(@jakarta.annotation.Nullable final PathPreviewVersion value) {
        this.backingStore.set("version", value);
    }
    /**
     * Sets the waitOutcomes property value. Assumed outcomes by Wait for event Step ID. Unspecified waits time out.
     * @param value Value to set for the waitOutcomes property.
     */
    public void setWaitOutcomes(@jakarta.annotation.Nullable final PreviewWaitOutcomes value) {
        this.backingStore.set("waitOutcomes", value);
    }
}
