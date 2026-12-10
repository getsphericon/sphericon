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
 * One field of the request a problem is about (ADR 0222)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class FieldProblem implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link FieldProblem} and sets the default values.
     */
    public FieldProblem() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link FieldProblem}
     */
    @jakarta.annotation.Nonnull
    public static FieldProblem createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new FieldProblem();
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
     * Gets the code property value. Why the field is refused: one value of the error catalog
     * @return a {@link ProblemCode}
     */
    @jakarta.annotation.Nullable
    public ProblemCode getCode() {
        return this.backingStore.get("code");
    }
    /**
     * Gets the detail property value. A human-readable explanation of this field&apos;s refusal
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDetail() {
        return this.backingStore.get("detail");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("code", (n) -> { this.setCode(n.getEnumValue(ProblemCode::forValue)); });
        deserializerMap.put("detail", (n) -> { this.setDetail(n.getStringValue()); });
        deserializerMap.put("pointer", (n) -> { this.setPointer(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the pointer property value. A JSON Pointer (RFC 6901) to the field in the request body: `/name`, `/content/subject`, `/entries/1/name`;an empty string is the body itself
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPointer() {
        return this.backingStore.get("pointer");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("code", this.getCode());
        writer.writeStringValue("detail", this.getDetail());
        writer.writeStringValue("pointer", this.getPointer());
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
     * Sets the code property value. Why the field is refused: one value of the error catalog
     * @param value Value to set for the code property.
     */
    public void setCode(@jakarta.annotation.Nullable final ProblemCode value) {
        this.backingStore.set("code", value);
    }
    /**
     * Sets the detail property value. A human-readable explanation of this field&apos;s refusal
     * @param value Value to set for the detail property.
     */
    public void setDetail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("detail", value);
    }
    /**
     * Sets the pointer property value. A JSON Pointer (RFC 6901) to the field in the request body: `/name`, `/content/subject`, `/entries/1/name`;an empty string is the body itself
     * @param value Value to set for the pointer property.
     */
    public void setPointer(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("pointer", value);
    }
}
