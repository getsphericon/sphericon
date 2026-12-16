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
 * One thing a review warns of (ADR 0272). A warning never blocks a schedule or a send.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ReviewWarning implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ReviewWarning} and sets the default values.
     */
    public ReviewWarning() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ReviewWarning}
     */
    @jakarta.annotation.Nonnull
    public static ReviewWarning createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ReviewWarning();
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
     * Gets the code property value. What the warning is
     * @return a {@link ReviewWarningCode}
     */
    @jakarta.annotation.Nullable
    public ReviewWarningCode getCode() {
        return this.backingStore.get("code");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("code", (n) -> { this.setCode(n.getEnumValue(ReviewWarningCode::forValue)); });
        deserializerMap.put("figures", (n) -> { this.setFigures(n.getObjectValue(ReviewWarningFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("finding", (n) -> { this.setFinding(n.getObjectValue(LintFinding::createFromDiscriminatorValue)); });
        deserializerMap.put("message", (n) -> { this.setMessage(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the figures property value. The figures behind the warning
     * @return a {@link ReviewWarningFigures}
     */
    @jakarta.annotation.Nullable
    public ReviewWarningFigures getFigures() {
        return this.backingStore.get("figures");
    }
    /**
     * Gets the finding property value. The lint finding behind a `content` warning
     * @return a {@link LintFinding}
     */
    @jakarta.annotation.Nullable
    public LintFinding getFinding() {
        return this.backingStore.get("finding");
    }
    /**
     * Gets the message property value. What to know, in the server&apos;s words
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getMessage() {
        return this.backingStore.get("message");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("code", this.getCode());
        writer.writeObjectValue("figures", this.getFigures());
        writer.writeObjectValue("finding", this.getFinding());
        writer.writeStringValue("message", this.getMessage());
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
     * Sets the code property value. What the warning is
     * @param value Value to set for the code property.
     */
    public void setCode(@jakarta.annotation.Nullable final ReviewWarningCode value) {
        this.backingStore.set("code", value);
    }
    /**
     * Sets the figures property value. The figures behind the warning
     * @param value Value to set for the figures property.
     */
    public void setFigures(@jakarta.annotation.Nullable final ReviewWarningFigures value) {
        this.backingStore.set("figures", value);
    }
    /**
     * Sets the finding property value. The lint finding behind a `content` warning
     * @param value Value to set for the finding property.
     */
    public void setFinding(@jakarta.annotation.Nullable final LintFinding value) {
        this.backingStore.set("finding", value);
    }
    /**
     * Sets the message property value. What to know, in the server&apos;s words
     * @param value Value to set for the message property.
     */
    public void setMessage(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("message", value);
    }
}
