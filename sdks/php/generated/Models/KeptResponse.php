<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The response an Enrollment keeps of one of its HTTP steps (ADR 0161), which later Steps read as`http.<name>`: its status and, when it was a JSON object it could keep, its body.
*/
class KeptResponse implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new KeptResponse and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return KeptResponse
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): KeptResponse {
        return new KeptResponse();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the body property value. The JSON object the response carried; absent when it was dropped
     * @return JsonObject|null
    */
    public function getBody(): ?JsonObject {
        $val = $this->getBackingStore()->get('body');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'body'");
    }

    /**
     * Gets the dropped property value. Why the body was dropped; absent when it was kept
     * @return HttpBodyDropped|null
    */
    public function getDropped(): ?HttpBodyDropped {
        $val = $this->getBackingStore()->get('dropped');
        if (is_null($val) || $val instanceof HttpBodyDropped) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dropped'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'body' => fn(ParseNode $n) => $o->setBody($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'dropped' => fn(ParseNode $n) => $o->setDropped($n->getEnumValue(HttpBodyDropped::class)),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the name property value. The name of the HTTP step that received it
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the status property value. The response's status code, a 2xx
     * @return int|null
    */
    public function getStatus(): ?int {
        $val = $this->getBackingStore()->get('status');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'status'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('body', $this->getBody());
        $writer->writeEnumValue('dropped', $this->getDropped());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('status', $this->getStatus());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the body property value. The JSON object the response carried; absent when it was dropped
     * @param JsonObject|null $value Value to set for the body property.
    */
    public function setBody(?JsonObject $value): void {
        $this->getBackingStore()->set('body', $value);
    }

    /**
     * Sets the dropped property value. Why the body was dropped; absent when it was kept
     * @param HttpBodyDropped|null $value Value to set for the dropped property.
    */
    public function setDropped(?HttpBodyDropped $value): void {
        $this->getBackingStore()->set('dropped', $value);
    }

    /**
     * Sets the name property value. The name of the HTTP step that received it
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the status property value. The response's status code, a 2xx
     * @param int|null $value Value to set for the status property.
    */
    public function setStatus(?int $value): void {
        $this->getBackingStore()->set('status', $value);
    }

}
