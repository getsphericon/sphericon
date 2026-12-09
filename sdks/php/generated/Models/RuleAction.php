<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * One Action of a Rule, run in order when the Rule fires. A flat shape: tag actions carry the tag name, http actions the call.
*/
class RuleAction implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RuleAction and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RuleAction
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RuleAction {
        return new RuleAction();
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
     * Gets the automationId property value. Automation to enroll the Contact in, once ever (enroll_automation)
     * @return string|null
    */
    public function getAutomationId(): ?string {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the body property value. Liquid JSON request body (http actions): Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON
     * @return string|null
    */
    public function getBody(): ?string {
        $val = $this->getBackingStore()->get('body');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'body'");
    }

    /**
     * Gets the clearSecret property value. Remove the signing secret on save (http actions)
     * @return bool|null
    */
    public function getClearSecret(): ?bool {
        $val = $this->getBackingStore()->get('clearSecret');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clearSecret'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getStringValue()),
            'body' => fn(ParseNode $n) => $o->setBody($n->getStringValue()),
            'clearSecret' => fn(ParseNode $n) => $o->setClearSecret($n->getBooleanValue()),
            'hasSecret' => fn(ParseNode $n) => $o->setHasSecret($n->getBooleanValue()),
            'headers' => fn(ParseNode $n) => $o->setHeaders($n->getCollectionOfObjectValues([AutomationHttpHeader::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'secret' => fn(ParseNode $n) => $o->setSecret($n->getStringValue()),
            'tag' => fn(ParseNode $n) => $o->setTag($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(RuleActionType::class)),
            'url' => fn(ParseNode $n) => $o->setUrl($n->getStringValue()),
        ];
    }

    /**
     * Gets the hasSecret property value. Whether a signing secret is stored (http actions, read only)
     * @return bool|null
    */
    public function getHasSecret(): ?bool {
        $val = $this->getBackingStore()->get('hasSecret');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hasSecret'");
    }

    /**
     * Gets the headers property value. Up to 5 request headers (http actions). On read, only the names are returned.
     * @return array<AutomationHttpHeader>|null
    */
    public function getHeaders(): ?array {
        $val = $this->getBackingStore()->get('headers');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationHttpHeader::class);
            /** @var array<AutomationHttpHeader>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'headers'");
    }

    /**
     * Gets the id property value. Action id (http actions). Assigned on save; send it back on edit so the action keeps its secrets.
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the secret property value. Signing secret (http actions): when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret.
     * @return string|null
    */
    public function getSecret(): ?string {
        $val = $this->getBackingStore()->get('secret');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secret'");
    }

    /**
     * Gets the tag property value. Tag name to apply to or remove from the Contact (apply_tag and remove_tag)
     * @return string|null
    */
    public function getTag(): ?string {
        $val = $this->getBackingStore()->get('tag');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tag'");
    }

    /**
     * Gets the type property value. Action kind
     * @return RuleActionType|null
    */
    public function getType(): ?RuleActionType {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof RuleActionType) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the url property value. URL to POST to (http actions). A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https.
     * @return string|null
    */
    public function getUrl(): ?string {
        $val = $this->getBackingStore()->get('url');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'url'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('automationId', $this->getAutomationId());
        $writer->writeStringValue('body', $this->getBody());
        $writer->writeBooleanValue('clearSecret', $this->getClearSecret());
        $writer->writeBooleanValue('hasSecret', $this->getHasSecret());
        $writer->writeCollectionOfObjectValues('headers', $this->getHeaders());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('secret', $this->getSecret());
        $writer->writeStringValue('tag', $this->getTag());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeStringValue('url', $this->getUrl());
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
     * Sets the automationId property value. Automation to enroll the Contact in, once ever (enroll_automation)
     * @param string|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?string $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the body property value. Liquid JSON request body (http actions): Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON
     * @param string|null $value Value to set for the body property.
    */
    public function setBody(?string $value): void {
        $this->getBackingStore()->set('body', $value);
    }

    /**
     * Sets the clearSecret property value. Remove the signing secret on save (http actions)
     * @param bool|null $value Value to set for the clearSecret property.
    */
    public function setClearSecret(?bool $value): void {
        $this->getBackingStore()->set('clearSecret', $value);
    }

    /**
     * Sets the hasSecret property value. Whether a signing secret is stored (http actions, read only)
     * @param bool|null $value Value to set for the hasSecret property.
    */
    public function setHasSecret(?bool $value): void {
        $this->getBackingStore()->set('hasSecret', $value);
    }

    /**
     * Sets the headers property value. Up to 5 request headers (http actions). On read, only the names are returned.
     * @param array<AutomationHttpHeader>|null $value Value to set for the headers property.
    */
    public function setHeaders(?array $value): void {
        $this->getBackingStore()->set('headers', $value);
    }

    /**
     * Sets the id property value. Action id (http actions). Assigned on save; send it back on edit so the action keeps its secrets.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the secret property value. Signing secret (http actions): when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret.
     * @param string|null $value Value to set for the secret property.
    */
    public function setSecret(?string $value): void {
        $this->getBackingStore()->set('secret', $value);
    }

    /**
     * Sets the tag property value. Tag name to apply to or remove from the Contact (apply_tag and remove_tag)
     * @param string|null $value Value to set for the tag property.
    */
    public function setTag(?string $value): void {
        $this->getBackingStore()->set('tag', $value);
    }

    /**
     * Sets the type property value. Action kind
     * @param RuleActionType|null $value Value to set for the type property.
    */
    public function setType(?RuleActionType $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the url property value. URL to POST to (http actions). A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https.
     * @param string|null $value Value to set for the url property.
    */
    public function setUrl(?string $value): void {
        $this->getBackingStore()->set('url', $value);
    }

}
