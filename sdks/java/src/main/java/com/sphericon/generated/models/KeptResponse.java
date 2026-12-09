package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * The response an Enrollment keeps of one of its HTTP steps (ADR 0161), which later Steps read as`http.&lt;name&gt;`: its status and, when it was a JSON object it could keep, its body.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class KeptResponse implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link KeptResponse} and sets the default values.
     */
    public KeptResponse() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link KeptResponse}
     */
    @jakarta.annotation.Nonnull
    public static KeptResponse createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new KeptResponse();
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
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the body property value. The JSON object the response carried; absent when it was dropped
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getBody() {
        return this.backingStore.get("body");
    }
    /**
     * Gets the dropped property value. Why the body was dropped; absent when it was kept
     * @return a {@link HttpBodyDropped}
     */
    @jakarta.annotation.Nullable
    public HttpBodyDropped getDropped() {
        return this.backingStore.get("dropped");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("body", (n) -> { this.setBody(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("dropped", (n) -> { this.setDropped(n.getEnumValue(HttpBodyDropped::forValue)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the name property value. The name of the HTTP step that received it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the status property value. The response&apos;s status code, a 2xx
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("body", this.getBody());
        writer.writeEnumValue("dropped", this.getDropped());
        writer.writeStringValue("name", this.getName());
        writer.writeIntegerValue("status", this.getStatus());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the body property value. The JSON object the response carried; absent when it was dropped
     * @param value Value to set for the body property.
     */
    public void setBody(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("body", value);
    }
    /**
     * Sets the dropped property value. Why the body was dropped; absent when it was kept
     * @param value Value to set for the dropped property.
     */
    public void setDropped(@jakarta.annotation.Nullable final HttpBodyDropped value) {
        this.backingStore.set("dropped", value);
    }
    /**
     * Sets the name property value. The name of the HTTP step that received it
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the status property value. The response&apos;s status code, a 2xx
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("status", value);
    }
}
